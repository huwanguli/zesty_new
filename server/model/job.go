package model

import "time"

type TestJob struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	JobID         string     `gorm:"size:36;uniqueIndex;not null" json:"job_id"`
	Name          string     `gorm:"size:255" json:"name"`
	JobType       string     `gorm:"size:16;not null;default:api" json:"job_type"`
	RunType       string     `gorm:"size:16;not null" json:"run_type"`
	SuiteID       *uint      `gorm:"null" json:"suite_id"`
	ScheduleID    *uint      `gorm:"null" json:"schedule_id"`
	Status        string     `gorm:"size:16;not null;default:pending" json:"status"`
	Total         int        `gorm:"not null;default:0" json:"total"`
	Passed        int        `gorm:"not null;default:0" json:"passed"`
	Failed        int        `gorm:"not null;default:0" json:"failed"`
	Skipped       int        `gorm:"not null;default:0" json:"skipped"`
	TriggeredBy   uint       `gorm:"not null;index" json:"triggered_by"`
	CreatedAt     time.Time  `json:"created_at"`
	StartedAt     *time.Time `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
}

type JobResult struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	JobID            string    `gorm:"size:36;not null;index" json:"job_id"`
	CaseKey          string    `gorm:"size:128;not null" json:"case_key"`
	CaseName         string    `gorm:"size:255" json:"case_name"`
	Status           string    `gorm:"size:16;not null" json:"status"`
	ErrorMessage     string    `gorm:"type:text" json:"error_message"`
	Extracts         JSONMap   `gorm:"type:json" json:"extracts"`
	RequestSnapshot  JSONMap   `gorm:"type:json" json:"request_snapshot"`
	ResponseSnapshot JSONMap   `gorm:"type:json" json:"response_snapshot"`
	DurationMs       int64     `gorm:"not null;default:0" json:"duration_ms"`
	CreatedAt        time.Time `json:"created_at"`
}
