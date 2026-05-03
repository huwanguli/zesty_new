package app
 
import (
	"Zest/internal/loader"
)

func runFile(targetPath, reportPath string) int {
	if ts, err := loader.LoadSuite(targetPath); err == nil && len(ts.Cases) > 0 {
		return runSuite(targetPath, ts, reportPath)
	}
	return runCase(targetPath)
}
