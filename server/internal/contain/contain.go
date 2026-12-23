// Package contain turns a panic into a logged, counted event on the
// goroutines where one table's bug must not end every table's game (ADR
// 0244, #7507).
//
// It is off until the server turns it on (Enable, from main.go). Tests,
// the bot arena and the soak never do, so there a panic still kills the
// process with its stack, which is what a programming error should do.
// A test of the containment itself turns it on for its own length.
//
// What it cannot do: a stack overflow, an out-of-memory kill, a
// concurrent map write and a deadlock are not panics, and no recover
// sees them. The record of which table was busy (ws/crash_record.go) is
// for those.
package contain

import (
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync/atomic"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
)

// enabled counts the Enables not yet undone, so tests may overlap.
var enabled atomic.Int32

// Enable turns containment on and returns the func that undoes it.
func Enable() (undo func()) {
	enabled.Add(1)
	var done atomic.Bool
	return func() {
		if done.CompareAndSwap(false, true) {
			enabled.Add(-1)
		}
	}
}

// Enabled reports whether containment is on. A deferred func that calls
// recover itself must ask first and leave the panic alone when it is
// off: re-panicking would lose nothing but clarity, not recovering keeps
// the runtime's own report.
func Enabled() bool { return enabled.Load() > 0 }

// Report logs a recovered panic value with the stack and counts it. Call
// it from the deferred func that recovered, so the stack still holds the
// frames that panicked. where is a metrics.Panic value; attrs are slog
// pairs naming the table. A nil log is the default one.
func Report(log *slog.Logger, where string, p any, attrs ...any) {
	metrics.PanicRecovered(where)
	if log == nil {
		log = slog.Default()
	}
	log.Error("panic recovered", append([]any{
		"where", where, "panic", fmt.Sprint(p), "stack", string(debug.Stack()),
	}, attrs...)...)
}

// Do runs fn and reports whether it panicked. With containment off it
// only runs fn. fn must hold its locks by defer.
func Do(log *slog.Logger, where string, fn func(), attrs ...any) (panicked bool) {
	if !Enabled() {
		fn()
		return false
	}
	defer func() {
		if p := recover(); p != nil {
			Report(log, where, p, attrs...)
			panicked = true
		}
	}()
	fn()
	return false
}
