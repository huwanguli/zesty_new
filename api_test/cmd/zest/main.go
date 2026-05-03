package main

import (
	"Zest/internal/app"
	"Zest/internal/runner"
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: zest run <target> [...] | zest serve [...]")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "serve":
		runServe(parseServeArgs(os.Args[2:]))
	case "run":
		if len(os.Args) < 3 {
			fmt.Println("usage: zest run <case|suite|dir> [--suite] [--fail-fast] [--workers N] [--timing] [--report <report.json>]")
			os.Exit(2)
		}
		targetPath := os.Args[2]
		reportPath, asSuite, failFast, workers, timing := parseArgs(os.Args[3:])
		runner.SetSuiteWorkers(workers)

		code := app.RunTarget(app.RunOptions{
			TargetPath:   targetPath,
			ReportPath:   reportPath,
			AsSuite:      asSuite,
			FailFast:     failFast,
			EnableTiming: timing,
		})
		os.Exit(code)
	default:
		fmt.Println("usage: zest run <target> [...] | zest serve [...]")
		os.Exit(2)
	}
}

func parseArgs(args []string) (reportPath string, asSuite bool, failFast bool, workers int, timing bool) {
	workers = 4
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--suite":
			asSuite = true
		case "--fail-fast":
			failFast = true
		case "--timing":
			timing = true
		case "--workers":
			if i+1 < len(args) {
				if n, err := strconv.Atoi(args[i+1]); err == nil && n > 0 {
					workers = n
				}
				i++
			}
		case "--report":
			if i+1 < len(args) {
				reportPath = args[i+1]
				i++
			}
		}
	}
	return
}

func parseServeArgs(args []string) serveConfig {
	cfg := serveConfig{
		amqpURL:   "amqp://Kanon:231310627@localhost:5672",
		queueName: "test.job.api",
		workers:   4,
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--amqp":
			if i+1 < len(args) {
				cfg.amqpURL = args[i+1]
				i++
			}
		case "--queue":
			if i+1 < len(args) {
				cfg.queueName = args[i+1]
				i++
			}
		case "--workers":
			if i+1 < len(args) {
				if n, err := strconv.Atoi(args[i+1]); err == nil && n > 0 {
					cfg.workers = n
				}
				i++
			}
		}
	}
	return cfg
}
