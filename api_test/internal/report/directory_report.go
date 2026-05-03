package report

import "time"

type DirectoryJSONReport struct {
	GeneratedAt string                      `json:"generated_at"`
	TargetDir   string                      `json:"target_dir"`
	Total       int                         `json:"total"`
	Passed      int                         `json:"passed"`
	Failed      int                         `json:"failed"`
	Details     []DirectoryJSONReportDetail `json:"details"`
}

type DirectoryJSONReportDetail struct {
	CaseName  string `json:"case_name"`
	CasePath  string `json:"case_path"`
	Status    string `json:"status"` // passed / failed
	ErrorCode string `json:"error_code,omitempty"`
	Error     string `json:"error,omitempty"`
}

func NewDirectoryReport(dir string) DirectoryJSONReport {
	return DirectoryJSONReport{
		GeneratedAt: time.Now().Format(time.RFC3339),
		TargetDir:   dir,
		Details:     make([]DirectoryJSONReportDetail, 0),
	}
}
