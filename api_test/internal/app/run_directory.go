package app

import (
	"encoding/json"
	"fmt"
	"os"

	"Zest/internal/finder"
	"Zest/internal/loader"
	"Zest/internal/report"
	"Zest/internal/runner"
	"Zest/internal/zerr"
)

func runDirectory(dir, reportPath string) int {
	files, err := finder.FindCaseFiles(dir)
	if err != nil {
		fmt.Printf("scan directory failed: %v\n", err)
		return 1
	}
	if len(files) == 0 {
		fmt.Printf("no case files found in directory: %s\n", dir)
		return 1
	}

	fmt.Printf("==> Running directory: %s (cases=%d)\n", dir, len(files))
	total, passed, failed := 0, 0, 0
	dr := report.NewDirectoryReport(dir)

	for _, f := range files {
		total++
		tc, err := loader.LoadCase(f)
		if err != nil {
			failed++
			fmt.Printf("[FAIL] %s: [%s] load error: %v\n", f, zerr.ConfigError, err)
			dr.Details = append(dr.Details, report.DirectoryJSONReportDetail{
				CaseName: f, CasePath: f, Status: "failed",
				ErrorCode: string(zerr.ConfigError), Error: err.Error(),
			})
			continue
		}

		if len(tc.Needs) > 0 {
			failed++
			msg := "case has needs in directory mode, please run via suite"
			fmt.Printf("[FAIL] %s (%s): [%s] %s\n", tc.Name, f, zerr.DependencyError, msg)
			dr.Details = append(dr.Details, report.DirectoryJSONReportDetail{
				CaseName: tc.Name, CasePath: f, Status: "failed",
				ErrorCode: string(zerr.DependencyError), Error: msg,
			})
			continue
		}

		cr := runner.RunCase(tc)
		if cr.Passed {
			passed++
			fmt.Printf("[PASS] %s (%s)\n", tc.Name, f)
			dr.Details = append(dr.Details, report.DirectoryJSONReportDetail{
				CaseName: tc.Name, CasePath: f, Status: "passed",
			})
		} else {
			failed++
			fmt.Printf("[FAIL] %s (%s): [%s] %s\n", tc.Name, f, cr.ErrorCode, cr.Error)
			dr.Details = append(dr.Details, report.DirectoryJSONReportDetail{
				CaseName: tc.Name, CasePath: f, Status: "failed",
				ErrorCode: cr.ErrorCode, Error: cr.Error,
			})
		}
	}

	dr.Total, dr.Passed, dr.Failed = total, passed, failed
	fmt.Printf("\nSummary: total=%d passed=%d failed=%d\n", total, passed, failed)

	if reportPath != "" {
		b, _ := json.MarshalIndent(dr, "", "  ")
		if err := os.WriteFile(reportPath, b, 0644); err != nil {
			fmt.Printf("write directory report failed: %v\n", err)
			return 1
		}
		fmt.Printf("Directory report written to: %s\n", reportPath)
	}

	if failed > 0 {
		return 1
	}
	return 0
}
