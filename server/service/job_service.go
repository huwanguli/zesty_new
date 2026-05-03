package service

import (
	"time"

	"zest-server/mq"
	"zest-server/model"
	"zest-server/repository"

	"github.com/google/uuid"
)

type JobService struct {
	jobRepo  *repository.JobRepo
	caseRepo *repository.CaseRepo
}

func NewJobService(jobRepo *repository.JobRepo, caseRepo *repository.CaseRepo) *JobService {
	return &JobService{jobRepo: jobRepo, caseRepo: caseRepo}
}

func (s *JobService) RunJob(caseIDs []uint, userID uint) (string, error) {
	jobID := uuid.New().String()

	cases := make([]mq.CaseDef, 0, len(caseIDs))
	for _, id := range caseIDs {
		tc, err := s.caseRepo.FindByID(id)
		if err != nil {
			return "", err
		}
		cases = append(cases, mq.CaseDef{
			CaseKey:       tc.CaseKey,
			Name:          tc.Name,
			BaseURL:       tc.BaseURL,
			Protocol:      tc.Protocol,
			Method:        tc.Method,
			Path:          tc.Path,
			Headers:       toStringMap(tc.Headers),
			Body:          tc.Body,
			Variables:     toStringAnyMap(tc.Variables),
			ValidateRules: toRuleArray(tc.ValidateRules),
			ExtractRules:  extractToStringMap(tc.ExtractRules),
			Needs:         tc.Needs,
		})
	}

	runType := "suite"
	if len(cases) == 1 {
		runType = "single"
	}

	now := time.Now()
	job := &model.TestJob{
		JobID:       jobID,
		JobType:     "api",
		RunType:     runType,
		Total:       len(cases),
		Status:      "pending",
		TriggeredBy: userID,
		StartedAt:   &now,
	}
	if err := s.jobRepo.CreateJob(job); err != nil {
		return "", err
	}

	jobMsg := &mq.JobMsg{
		JobID:   jobID,
		JobType: "api",
		RunType: runType,
		Env:     mq.EnvConfig{},
		Cases:   cases,
		SuiteConf: mq.SuiteConfig{
			FailFast: false,
		},
	}

	if err := mq.PublishJob("test.job.api", jobMsg); err != nil {
		return "", err
	}

	job.Status = "running"
	_ = s.jobRepo.UpdateJob(job)

	return jobID, nil
}

type JobStatus struct {
	Job     *model.TestJob    `json:"job"`
	Results []model.JobResult `json:"results"`
}

func (s *JobService) GetJobStatus(jobID string) (*JobStatus, error) {
	job, err := s.jobRepo.FindByJobID(jobID)
	if err != nil {
		return nil, err
	}
	results, err := s.jobRepo.FindResults(jobID)
	if err != nil {
		return nil, err
	}
	return &JobStatus{Job: job, Results: results}, nil
}

func (s *JobService) ListJobs(userID uint, page, pageSize int) ([]model.TestJob, int64, error) {
	offset := (page - 1) * pageSize
	return s.jobRepo.List(userID, offset, pageSize)
}

func (s *JobService) HandleResult(result *mq.ResultMsg) {
	if result.EventType == "case_done" {
		r := &model.JobResult{
			JobID:            result.JobID,
			CaseKey:          result.CaseKey,
			CaseName:         result.CaseName,
			Status:           result.Status,
			ErrorMessage:     result.ErrorMessage,
			Extracts:         result.Extracts,
			RequestSnapshot:  result.RequestSnapshot,
			ResponseSnapshot: result.ResponseSnapshot,
			DurationMs:       result.DurationMs,
		}
		_ = s.jobRepo.UpsertResult(r)
	}

	if result.EventType == "job_done" {
		job, err := s.jobRepo.FindByJobID(result.JobID)
		if err != nil {
			return
		}
		now := time.Now()
		job.Status = "completed"
		job.FinishedAt = &now

		results, _ := s.jobRepo.FindResults(result.JobID)
		passed, failed, skipped := 0, 0, 0
		for _, r := range results {
			switch r.Status {
			case "passed":
				passed++
			case "failed":
				failed++
			case "skipped":
				skipped++
			}
		}
		job.Passed = passed
		job.Failed = failed
		job.Skipped = skipped
		_ = s.jobRepo.UpdateJob(job)
	}
}

func toStringMap(m model.JSONMap) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out
}

func toStringAnyMap(m model.JSONMap) map[string]interface{} {
	return map[string]interface{}(m)
}

func toRuleArray(arr model.JSONArray) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(arr))
	for _, item := range arr {
		if m, ok := item.(map[string]interface{}); ok {
			out = append(out, m)
		}
	}
	return out
}

func extractToStringMap(m model.JSONMap) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out
}

func StartResultConsumer(svc *JobService) error {
	return mq.ConsumeResults(func(result *mq.ResultMsg) {
		svc.HandleResult(result)
	})
}
