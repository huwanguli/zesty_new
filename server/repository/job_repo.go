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
