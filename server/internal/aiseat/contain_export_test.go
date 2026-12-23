package aiseat

import "time"

// SetPanicRetryWaitForTest shortens the wait after a runner's panic.
func SetPanicRetryWaitForTest(d time.Duration) (restore func()) {
	old := panicRetryWait
	panicRetryWait = d
	return func() { panicRetryWait = old }
}
