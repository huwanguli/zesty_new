package app

import (
	"fmt"
	"os"

	"Zest/internal/runner"
)

type RunOptions struct {
	TargetPath   string
	ReportPath   string
	AsSuite      bool
	FailFast     bool
	EnableTiming bool
}

func RunTarget(opts RunOptions) int {
	runner.SetTimingEnabled(opts.EnableTiming)

	info, err := os.Stat(opts.TargetPath)
	if err != nil {
		fmt.Printf("invalid target: %v\n", err)
		return 1
	}

	if info.IsDir() {
		if opts.AsSuite {
			return runDirectoryAsSuite(opts.TargetPath, opts.ReportPath, opts.FailFast)
		}
		return runDirectory(opts.TargetPath, opts.ReportPath)
	}
	return runFile(opts.TargetPath, opts.ReportPath)
}
