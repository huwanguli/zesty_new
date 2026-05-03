package app

import (
	"fmt"
	"path/filepath"

	"Zest/internal/finder"
	"Zest/internal/model"
	"Zest/internal/report"
	"Zest/internal/runner"
)

func runDirectoryAsSuite(dir, reportPath string, failFast bool) int {
	files, err := finder.FindCaseFiles(dir)
	if err != nil {
		fmt.Printf("scan directory failed: %v\n", err)
		return 1
	}
	if len(files) == 0 {
		fmt.Printf("no case files found in directory: %s\n", dir)
		return 1
	}

	cases := make([]string, 0, len(files))
	for _, f := range files {
		rel, err := filepath.Rel(dir, f)
		if err != nil {
			cases = append(cases, f) // 兜底
			continue
		}
		cases = append(cases, rel)
	}

	ts := &model.TestSuite{
		Name:     "auto-suite:" + dir,
		Cases:    cases,
		FailFast: failFast,
	}

	fmt.Printf("==> Running auto suite from dir: %s (cases=%d, fail_fast=%v)\n", dir, len(cases), failFast)

	// 关键：虚拟 suite 路径，确保 baseDir=dir
	suitePath := filepath.Join(dir, "__auto_suite__.yaml")
	sr := runner.RunSuite(suitePath, ts)

	for _, d := range sr.Details {
		switch d.Result.Status {
		case runner.CasePassed:
			if d.Result.TotalDurationMs > 0 {
				fmt.Printf("[PASS] id=%s name=%s (%s) (%dms)\n", d.CaseID, d.CaseName, d.CasePath, d.Result.TotalDurationMs)
			} else {
				fmt.Printf("[PASS] id=%s name=%s (%s)\n", d.CaseID, d.CaseName, d.CasePath)
			}
		case runner.CaseFailed:
			fmt.Printf("[FAIL] id=%s name=%s (%s): [%s] %s\n",
				d.CaseID, d.CaseName, d.CasePath, d.Result.ErrorCode, d.Result.Error)
		case runner.CaseSkipped:
			fmt.Printf("[SKIP] id=%s name=%s (%s): [%s] %s\n",
				d.CaseID, d.CaseName, d.CasePath, d.Result.ErrorCode, d.Result.Error)
		}
	}
	fmt.Printf("\nSummary: total=%d passed=%d failed=%d skipped=%d\n", sr.Total, sr.Passed, sr.Failed, sr.Skipped)

	if reportPath != "" {
		r := report.BuildSuiteJSONReport(ts.Name, sr)
		if err := report.WriteJSON(reportPath, r); err != nil {
			fmt.Printf("write report failed: %v\n", err)
			return 1
		}
		fmt.Printf("Report written to: %s\n", reportPath)
	}

	if sr.Failed > 0 || sr.Skipped > 0 {
		return 1
	}
	return 0
}
