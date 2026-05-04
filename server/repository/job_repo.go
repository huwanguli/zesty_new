package repository

import (
	"zest-server/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type JobRepo struct {
	db *gorm.DB
}

func NewJobRepo(db *gorm.DB) *JobRepo { return &JobRepo{db: db} }

func (r *JobRepo) CreateJob(job *model.TestJob) error { return r.db.Create(job).Error }

func (r *JobRepo) UpdateJob(job *model.TestJob) error { return r.db.Save(job).Error }

func (r *JobRepo) FindByJobID(jobID string) (*model.TestJob, error) {
	var job model.TestJob
	err := r.db.Where("job_id = ?", jobID).First(&job).Error
	return &job, err
}

func (r *JobRepo) List(userID uint, offset, limit int) ([]model.TestJob, int64, error) {
	var jobs []model.TestJob
	var total int64
	query := r.db.Model(&model.TestJob{}).Where("triggered_by = ?", userID)
	query.Count(&total)
	err := query.Order("created_at desc").Offset(offset).Limit(limit).Find(&jobs).Error
	return jobs, total, err
}

func (r *JobRepo) UpsertResult(result *model.JobResult) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "job_id"}, {Name: "case_key"}},
		DoUpdates: clause.AssignmentColumns([]string{"status", "error_message", "extracts", "request_snapshot", "response_snapshot", "duration_ms"}),
	}).Create(result).Error
}

func (r *JobRepo) FindResults(jobID string) ([]model.JobResult, error) {
	var results []model.JobResult
	err := r.db.Where("job_id = ?", jobID).Order("created_at asc").Find(&results).Error
	return results, err
}

type LatestCaseResult struct {
	CaseKey  string
	JobID    string
	Status   string
	DoneAt   string
}

func (r *JobRepo) LatestByCaseKeys(caseKeys []string) (map[string]LatestCaseResult, error) {
	if len(caseKeys) == 0 {
		return map[string]LatestCaseResult{}, nil
	}
	var results []struct {
		CaseKey string
		JobID   string
		Status  string
		DoneAt  string
	}
	// Subquery: get max created_at per case_key
	r.db.Raw(`
		SELECT jr.case_key, jr.job_id, jr.status, jr.created_at as done_at
		FROM job_results jr
		INNER JOIN (
			SELECT case_key, MAX(created_at) as max_created
			FROM job_results
			WHERE case_key IN ?
			GROUP BY case_key
		) latest ON jr.case_key = latest.case_key AND jr.created_at = latest.max_created
	`, caseKeys).Scan(&results)

	m := make(map[string]LatestCaseResult, len(results))
	for _, r := range results {
		m[r.CaseKey] = LatestCaseResult{CaseKey: r.CaseKey, JobID: r.JobID, Status: r.Status, DoneAt: r.DoneAt}
	}
	return m, nil
}

type LatestSuiteJob struct {
	SuiteID uint
	JobID   string
	Status  string
	DoneAt  string
}

func (r *JobRepo) LatestBySuiteIDs(suiteIDs []uint) (map[uint]LatestSuiteJob, error) {
	if len(suiteIDs) == 0 {
		return map[uint]LatestSuiteJob{}, nil
	}
	var results []struct {
		SuiteID uint
		JobID   string
		Status  string
		DoneAt  string
	}
	r.db.Raw(`
		SELECT tj.suite_id, tj.job_id, tj.status, COALESCE(tj.finished_at, tj.created_at) as done_at
		FROM test_jobs tj
		INNER JOIN (
			SELECT suite_id, MAX(id) as max_id
			FROM test_jobs
			WHERE suite_id IN ? AND status != 'pending' AND status != 'running'
			GROUP BY suite_id
		) latest ON tj.suite_id = latest.suite_id AND tj.id = latest.max_id
	`, suiteIDs).Scan(&results)

	m := make(map[uint]LatestSuiteJob, len(results))
	for _, r := range results {
		m[r.SuiteID] = LatestSuiteJob{SuiteID: r.SuiteID, JobID: r.JobID, Status: r.Status, DoneAt: r.DoneAt}
	}
	return m, nil
}

type LatestScheduleJob struct {
	ScheduleID uint
	JobID      string
	Status     string
	DoneAt     string
}

func (r *JobRepo) LatestByScheduleIDs(scheduleIDs []uint) (map[uint]LatestScheduleJob, error) {
	if len(scheduleIDs) == 0 {
		return map[uint]LatestScheduleJob{}, nil
	}
	var results []LatestScheduleJob
	r.db.Raw(`
		SELECT tj.schedule_id, tj.job_id, tj.status, COALESCE(tj.finished_at, tj.created_at) as done_at
		FROM test_jobs tj
		INNER JOIN (
			SELECT schedule_id, MAX(id) as max_id
			FROM test_jobs
			WHERE schedule_id IN ? AND status != 'pending' AND status != 'running'
			GROUP BY schedule_id
		) latest ON tj.schedule_id = latest.schedule_id AND tj.id = latest.max_id
	`, scheduleIDs).Scan(&results)

	m := make(map[uint]LatestScheduleJob, len(results))
	for _, r := range results {
		m[r.ScheduleID] = r
	}
	return m, nil
}

type DailyStats struct {
	Date   string
	Passed int
	Failed int
	Total  int
}

type DashboardStats struct {
	TotalCases    int
	TotalSuites   int
	TotalJobs     int
	PassRate      float64
	TotalDuration float64
	Trend         []DailyStats
	TopFailures   []TopFailure
}

type TopFailure struct {
	CaseKey string
	Count   int
}

func (r *JobRepo) GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{}

	type CountResult struct{ C int }
	var cr CountResult
	r.db.Raw("SELECT COUNT(*) as c FROM test_cases").Scan(&cr)
	stats.TotalCases = cr.C
	r.db.Raw("SELECT COUNT(*) as c FROM test_suites").Scan(&cr)
	stats.TotalSuites = cr.C
	r.db.Raw("SELECT COUNT(*) as c FROM test_jobs WHERE status = 'completed'").Scan(&cr)
	stats.TotalJobs = cr.C

	type RateResult struct{ R float64 }
	var rr RateResult
	r.db.Raw(`SELECT COALESCE(SUM(CASE WHEN status='passed' THEN 1 ELSE 0 END)*1.0/NULLIF(COUNT(*),0), 0) as r FROM job_results WHERE created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY)`).Scan(&rr)
	stats.PassRate = rr.R

	type AvgResult struct{ A float64 }
	var ar AvgResult
	r.db.Raw(`SELECT CAST(COALESCE(AVG(duration_ms), 0) AS DECIMAL(10,2)) as a FROM job_results WHERE created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY)`).Scan(&ar)
	stats.TotalDuration = ar.A

	r.db.Raw(`
		SELECT DATE(created_at) as date, COUNT(*) as total,
			SUM(CASE WHEN status='passed' THEN 1 ELSE 0 END) as passed,
			SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END) as failed
		FROM job_results
		WHERE created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
		GROUP BY DATE(created_at) ORDER BY date
	`).Scan(&stats.Trend)

	r.db.Raw(`
		SELECT case_key, COUNT(*) as count
		FROM job_results
		WHERE status = 'failed' AND created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY)
		GROUP BY case_key ORDER BY count DESC LIMIT 5
	`).Scan(&stats.TopFailures)

	return stats, nil
}
