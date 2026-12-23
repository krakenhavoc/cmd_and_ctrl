package aiseat

// contain.go keeps a panic on a bot's goroutine to its table (ADR 0244,
// #7507). Only a runner built by Start is contained, and only in the
// server: a stepped runner (the arena, the soak) and a test panic as
// they always did.

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
)

// panicRetryWait is how long a runner waits before it looks at the table
// again after a panic. A var only for tests.
var panicRetryWait = time.Second

// stepContained is step for the runner's own goroutine. After a panic
// the seat tries again, since nothing else will wake it if the table is
// waiting on it; each try is charged to the table, which is closed on
// the ws.MaxTablePanics-th rather than left hanging on a bot that cannot
// answer.
func (r *Runner) stepContained(ctx context.Context) bool {
	for {
		var more bool
		panicked, closed := r.room.Contain(r.log, metrics.PanicBot, func() { more = r.step(ctx) })
		if !panicked {
			return more
		}
		if closed {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(panicRetryWait):
		}
	}
}

// askPolicy runs one question to the policy. A panic in it is an error
// like any other, so the seat plays its fallback move and the table goes
// on without being charged; the log line and the metric say it happened.
//
// The table is marked busy while the policy thinks, for a crash no
// recover can catch, unless the policy asks a model: that wait is not
// this process's work, and it would name the table in crashes it had no
// part in.
func (r *Runner) askPolicy(ask func() error) (err error) {
	// (A runner built for a unit test may have no room.)
	if _, waits := Capability[Spender](r.policy); !waits && r.room != nil {
		defer r.room.Busy()()
	}
	defer func() {
		if !contain.Enabled() {
			return
		}
		if p := recover(); p != nil {
			var table uuid.UUID
			if r.room != nil {
				table = r.room.ID()
			}
			contain.Report(r.log, metrics.PanicPolicy, p, "game_id", table)
			err = fmt.Errorf("aiseat: policy panicked: %v", p)
		}
	}()
	return ask()
}

// enumerate runs an enumeration of the seat's moves with the table
// marked busy: it runs trials of the engine outside the room's lock.
func (r *Runner) enumerate(ask func() []legal.Move) []legal.Move {
	defer r.room.Busy()()
	return ask()
}
