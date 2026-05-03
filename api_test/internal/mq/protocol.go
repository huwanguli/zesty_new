package mq

import (
	"encoding/json"
	"fmt"
)

type JobMsg struct {
	JobID     string      `json:"job_id"`
	JobType   string      `json:"job_type"`
	RunType   string      `json:"run_type"`
	SuiteID   uint        `json:"suite_id,omitempty"`
	Env       EnvConfig   `json:"environment"`
	Cases     []CaseDef   `json:"cases"`
	SuiteConf SuiteConfig `json:"suite_config"`
}

type EnvConfig struct {
	BaseURL   string                 `json:"base_url"`
	Variables map[string]interface{} `json:"variables"`
}

type CaseDef struct {
	CaseKey       string                   `json:"case_key"`
	Name          string                   `json:"name"`
	BaseURL       string                   `json:"base_url"`
	Protocol      string                   `json:"protocol"`
	Method        string                   `json:"method"`
	Path          string                   `json:"path"`
	Headers       map[string]string        `json:"headers"`
	Body          map[string]interface{}   `json:"body"`
	Variables     map[string]interface{}   `json:"variables"`
	ValidateRules []map[string]interface{} `json:"validate_rules"`
	ExtractRules  map[string]string        `json:"extract_rules"`
	Needs         []string                 `json:"needs"`
}

type SuiteConfig struct {
	FailFast bool `json:"fail_fast"`
}

type ResultMsg struct {
	JobID            string                 `json:"job_id"`
	CaseKey          string                 `json:"case_key"`
	CaseName         string                 `json:"case_name"`
	Status           string                 `json:"status"`
	ErrorMessage     string                 `json:"error_message"`
	Extracts         map[string]interface{} `json:"extracts"`
	RequestSnapshot  map[string]interface{} `json:"request_snapshot"`
	ResponseSnapshot map[string]interface{} `json:"response_snapshot"`
	DurationMs       int64                  `json:"duration_ms"`
	EventType        string                 `json:"event_type"`
	Total            int                    `json:"total,omitempty"`
	Passed           int                    `json:"passed,omitempty"`
	Failed           int                    `json:"failed,omitempty"`
	Skipped          int                    `json:"skipped,omitempty"`
}

func ParseJob(data []byte) (*JobMsg, error) {
	var job JobMsg
	if err := json.Unmarshal(data, &job); err != nil {
		return nil, fmt.Errorf("parse job: %w", err)
	}
	return &job, nil
}

func MarshalResult(r *ResultMsg) ([]byte, error) {
	return json.Marshal(r)
}
