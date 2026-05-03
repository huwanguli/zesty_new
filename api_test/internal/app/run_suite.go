package app

import (
	"Zest/internal/model"
	"Zest/internal/report"
	"Zest/internal/runner"
	"fmt"
)

func runSuite(targetPath string, ts *model.TestSuite, reportPath string) int {
	fmt.Printf("==> Running suite: %s (fail_fast=%v)\n", ts.Name, ts.FailFast)
	sr := runner.RunSuite(targetPath, ts)

	for _, d := range sr.Details {
		switch d.Result.Status {
		case runner.CasePassed:
			fmt.Printf("[PASS] id=%s name=%s (%s)\n", d.CaseID, d.CaseName, d.CasePath)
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
