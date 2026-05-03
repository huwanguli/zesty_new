package app

import (
	"Zest/internal/loader"
	"Zest/internal/runner"
	"Zest/internal/zerr"
	"fmt"
)

func runCase(targetPath string) int {
	tc, err := loader.LoadCase(targetPath)
	if err != nil {
		fmt.Printf("load case error: [%s] %v\n", zerr.ConfigError, err)
		return 1
	}

	cr := runner.RunCase(tc)
	if cr.Passed {
		fmt.Printf("[PASS] %s\n", tc.Name)
		return 0
	}

	fmt.Printf("[FAIL] %s: [%s] %s\n", tc.Name, cr.ErrorCode, cr.Error)
	return 1
}
