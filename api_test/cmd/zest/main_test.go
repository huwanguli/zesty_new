package main

import "testing"

func TestParseArgs_Defaults(t *testing.T) {
	report, asSuite, failFast, workers, _ := parseArgs([]string{})

	if report != "" {
		t.Fatalf("report should be empty, got %q", report)
	}
	if asSuite {
		t.Fatalf("asSuite default should be false")
	}
	if failFast {
		t.Fatalf("failFast default should be false")
	}
	if workers != 4 {
		t.Fatalf("workers default should be 4, got %d", workers)
	}
}

func TestParseArgs_AllFlags(t *testing.T) {
	args := []string{
		"--suite",
		"--fail-fast",
		"--workers", "8",
		"--report", "reports/out.json",
	}
	report, asSuite, failFast, workers, _ := parseArgs(args)

	if !asSuite {
		t.Fatalf("asSuite should be true")
	}
	if !failFast {
		t.Fatalf("failFast should be true")
	}
	if workers != 8 {
		t.Fatalf("workers should be 8, got %d", workers)
	}
	if report != "reports/out.json" {
		t.Fatalf("report mismatch: %q", report)
	}
}

func TestParseArgs_InvalidWorkers_FallbackDefault(t *testing.T) {
	cases := [][]string{
		{"--workers", "0"},
		{"--workers", "-3"},
		{"--workers", "abc"},
		{"--workers"}, // missing value
	}

	for i, args := range cases {
		_, _, _, workers, _ := parseArgs(args)
		if workers != 4 {
			t.Fatalf("case %d: workers should fallback to 4, got %d", i, workers)
		}
	}
}

func TestParseArgs_OrderIndependent(t *testing.T) {
	args := []string{
		"--report", "r.json",
		"--workers", "6",
		"--suite",
		"--fail-fast",
	}
	report, asSuite, failFast, workers, _ := parseArgs(args)

	if report != "r.json" || !asSuite || !failFast || workers != 6 {
		t.Fatalf("unexpected parse result: report=%q asSuite=%v failFast=%v workers=%d",
			report, asSuite, failFast, workers)
	}
}
