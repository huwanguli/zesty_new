package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"zest-server/repository"
)

const reportTemplate = `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.Title}} — Zest Test Report</title>
<style>
  :root {
    --bg: #0b0f14; --card: #161b22; --border: #30363d;
    --text: #e6edf3; --muted: #8b949e;
    --green: #3fb950; --red: #f85149; --orange: #d2991d; --blue: #58a6ff;
    --font-mono: 'JetBrains Mono', 'Cascadia Code', 'Consolas', monospace;
  }
  * { margin: 0; padding: 0; box-sizing: border-box; }
  body {
    background: var(--bg); color: var(--text); font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
    padding: 32px; line-height: 1.6;
  }
  h1 { font-size: 24px; margin-bottom: 4px; }
  .sub { color: var(--muted); font-size: 14px; margin-bottom: 24px; }
  .summary { display: flex; gap: 24px; margin-bottom: 24px; }
  .summary-item { background: var(--card); border: 1px solid var(--border); border-radius: 8px; padding: 16px 20px; text-align: center; min-width: 100px; }
  .summary-label { font-size: 12px; color: var(--muted); text-transform: uppercase; letter-spacing: 0.5px; }
  .summary-value { font-size: 28px; font-weight: 700; font-family: var(--font-mono); }
  .green { color: var(--green); } .red { color: var(--red); } .blue { color: var(--blue); }
  .result-item { background: var(--card); border: 1px solid var(--border); border-radius: 8px; padding: 14px 18px; margin-bottom: 10px; }
  .result-header { display: flex; align-items: center; gap: 12px; margin-bottom: 6px; }
  .result-status { padding: 2px 8px; border-radius: 4px; font-size: 12px; font-weight: 600; }
  .status-passed { color: var(--green); background: rgba(63,185,80,0.12); }
  .status-failed { color: var(--red); background: rgba(248,81,73,0.12); }
  .status-skipped { color: var(--orange); background: rgba(210,153,29,0.12); }
  .result-path { font-family: var(--font-mono); font-size: 14px; }
  .result-meta { font-size: 12px; color: var(--muted); }
  .result-error { color: var(--red); font-size: 13px; margin-top: 6px; }
  .resp-preview { font-family: var(--font-mono); font-size: 12px; background: rgba(88,166,255,0.05); border: 1px solid var(--border); border-radius: 4px; padding: 8px 12px; margin-top: 6px; max-height: 200px; overflow: auto; white-space: pre-wrap; word-break: break-all; color: var(--muted); }
</style>
</head>
<body>
  <h1>Zest Test Report</h1>
  <div class="sub">{{.Name}} | {{.RunAt}} | {{.RunType}}</div>

  <div class="summary">
    <div class="summary-item"><div class="summary-label">Total</div><div class="summary-value blue">{{.Total}}</div></div>
    <div class="summary-item"><div class="summary-label">Passed</div><div class="summary-value green">{{.Passed}}</div></div>
    <div class="summary-item"><div class="summary-label">Failed</div><div class="summary-value red">{{.Failed}}</div></div>
    <div class="summary-item"><div class="summary-label">Rate</div><div class="summary-value {{if ge .PassRate 90.0}}green{{else if ge .PassRate 70.0}}orange{{else}}red{{end}}">{{printf "%.1f" .PassRate}}%</div></div>
  </div>

  {{range .Results}}
  <div class="result-item">
    <div class="result-header">
      <span class="result-status status-{{.Status}}">{{.Status}}</span>
      <span class="result-meta" style="font-family:var(--font-mono);color:var(--blue)">{{.CaseKey}}</span>
      <span class="result-path">{{.Method}} {{.Path}}</span>
      <span style="flex:1"></span>
      <span class="result-meta">{{.DurationMs}}ms</span>
    </div>
    {{if .ErrorMessage}}
    <div class="result-error">` + "`" + `{{.ErrorMessage}}` + "`" + `</div>
    {{end}}
    {{if .RespBody}}
    <div class="resp-preview">{{.RespBody}}</div>
    {{end}}
  </div>
  {{end}}
</body>
</html>`

type reportData struct {
	Title    string
	Name     string
	RunAt    string
	RunType  string
	Total    int
	Passed   int
	Failed   int
	PassRate float64
	Results  []reportResult
}

type reportResult struct {
	CaseKey      string
	Method       string
	Path         string
	Status       string
	ErrorMessage string
	DurationMs   int64
	RespBody     string
}

type ReportService struct {
	jobRepo    *repository.JobRepo
	outputDir  string
	baseURL    string
}

func NewReportService(jobRepo *repository.JobRepo, outputDir, baseURL string) *ReportService {
	os.MkdirAll(outputDir, 0755)
	return &ReportService{jobRepo: jobRepo, outputDir: outputDir, baseURL: baseURL}
}

func (s *ReportService) Generate(jobID string) (string, error) {
	job, err := s.jobRepo.FindByJobID(jobID)
	if err != nil {
		return "", fmt.Errorf("job not found: %w", err)
	}

	results, err := s.jobRepo.FindResults(jobID)
	if err != nil {
		return "", err
	}

	total := job.Total
	if total == 0 {
		total = len(results)
	}
	passRate := 0.0
	if total > 0 {
		passRate = float64(job.Passed) / float64(total) * 100
	}

	rr := make([]reportResult, 0, len(results))
	for _, r := range results {
		method := ""
		path := ""
		respBody := ""
		if r.RequestSnapshot != nil {
			if m, ok := r.RequestSnapshot["method"].(string); ok {
				method = m
			}
			if p, ok := r.RequestSnapshot["path"].(string); ok {
				path = p
			}
		}
		if r.ResponseSnapshot != nil {
			if body, ok := r.ResponseSnapshot["body"]; ok {
				respBody = string(jsonMarshalIndent(body))
			}
			if r.ResponseSnapshot["raw"] != nil {
				if raw, ok := r.ResponseSnapshot["raw"].(string); ok && raw != "" {
					respBody = raw
				}
			}
		}

		rr = append(rr, reportResult{
			CaseKey:      r.CaseKey,
			Method:       method,
			Path:         path,
			Status:       r.Status,
			ErrorMessage: r.ErrorMessage,
			DurationMs:   r.DurationMs,
			RespBody:     respBody,
		})
	}

	data := reportData{
		Title:    "Test Report - " + job.Name,
		Name:     job.Name,
		RunAt:    job.CreatedAt.Format("2006-01-02 15:04:05"),
		RunType:  job.RunType,
		Total:    total,
		Passed:   job.Passed,
		Failed:   job.Failed,
		PassRate: passRate,
		Results:  rr,
	}

	tmpl, err := template.New("report").Parse(reportTemplate)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	filename := filepath.Join(s.outputDir, jobID+".html")
	if err := os.WriteFile(filename, buf.Bytes(), 0644); err != nil {
		return "", err
	}

	return filename, nil
}

func (s *ReportService) GetReport(jobID string) ([]byte, error) {
	filename := filepath.Join(s.outputDir, jobID+".html")
	return os.ReadFile(filename)
}

func jsonMarshalIndent(v interface{}) []byte {
	b, _ := json.MarshalIndent(v, "", "  ")
	return b
}
