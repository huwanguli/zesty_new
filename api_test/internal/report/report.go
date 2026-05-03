package report

import (
	"encoding/json"
	"os"
	"time"

	"Zest/internal/runner"
)

type JSONReport struct {
	GeneratedAt string                 `json:"generated_at"`
	SuiteName   string                 `json:"suite_name"`
	Total       int                    `json:"total"`
	Passed      int                    `json:"passed"`
	Failed      int                    `json:"failed"`
	Skipped     int                    `json:"skipped"`
	Details     []JSONReportCaseDetail `json:"details"`
}

type JSONReportCaseDetail struct {
	CaseID    string `json:"case_id"`
	CaseName  string `json:"case_name"`
	CasePath  string `json:"case_path"`
	Status    string `json:"status"`
	Passed    bool   `json:"passed"`
	ErrorCode string `json:"error_code,omitempty"`
	Error     string `json:"error,omitempty,omitempty"`
}

func BuildSuiteJSONReport(suiteName string, sr runner.SuiteResult) JSONReport {
	details := make([]JSONReportCaseDetail, 0, len(sr.Details))
	for _, d := range sr.Details {
		details = append(details, JSONReportCaseDetail{
			CaseID:    d.CaseID,
			CaseName:  d.CaseName,
			CasePath:  d.CasePath,
			Status:    string(d.Result.Status),
			Passed:    d.Result.Passed,
			ErrorCode: d.Result.ErrorCode,
			Error:     d.Result.Error,
		})
	}

	return JSONReport{
		GeneratedAt: time.Now().Format(time.RFC3339),
		SuiteName:   suiteName,
		Total:       sr.Total,
		Passed:      sr.Passed,
		Failed:      sr.Failed,
		Skipped:     sr.Skipped,
		Details:     details,
	}
}

func WriteJSON(path string, r JSONReport) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
