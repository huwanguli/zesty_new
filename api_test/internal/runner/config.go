package runner

import "sync/atomic"

var suiteWorkers int32 = 4

func SetSuiteWorkers(n int) {
	if n <= 0 {
		n = 4
	}
	atomic.StoreInt32(&suiteWorkers, int32(n))
}

func getSuiteWorkers() int {
	n := int(atomic.LoadInt32(&suiteWorkers))
	if n <= 0 {
		return 4
	}
	return n
}

var timingEnabled int32 = 0

func SetTimingEnabled(v bool) {
	if v {
		atomic.StoreInt32(&timingEnabled, 1)
	} else {
		atomic.StoreInt32(&timingEnabled, 0)
	}
}

func isTimingEnabled() bool {
	return atomic.LoadInt32(&timingEnabled) == 1
}
