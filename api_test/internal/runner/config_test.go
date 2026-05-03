package runner

import "testing"

func TestSetSuiteWorkers_Valid(t *testing.T) {
	SetSuiteWorkers(8)
	if got := getSuiteWorkers(); got != 8 {
		t.Fatalf("expected workers=8, got=%d", got)
	}
}

func TestSetSuiteWorkers_InvalidFallback(t *testing.T) {
	SetSuiteWorkers(0)
	if got := getSuiteWorkers(); got != 4 {
		t.Fatalf("expected fallback workers=4 for 0, got=%d", got)
	}

	SetSuiteWorkers(-3)
	if got := getSuiteWorkers(); got != 4 {
		t.Fatalf("expected fallback workers=4 for negative, got=%d", got)
	}
}

func TestSetSuiteWorkers_Overwrite(t *testing.T) {
	SetSuiteWorkers(2)
	if got := getSuiteWorkers(); got != 2 {
		t.Fatalf("expected workers=2, got=%d", got)
	}

	SetSuiteWorkers(16)
	if got := getSuiteWorkers(); got != 16 {
		t.Fatalf("expected workers=16, got=%d", got)
	}
}
