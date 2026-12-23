package aiseat_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics/metricstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// contain_test.go — ADR 0244 (#7507): a bot's panic is its table's.

type buggyPolicy struct{}

func (buggyPolicy) Name() string { return "buggy" }
func (buggyPolicy) Decide(context.Context, aiseat.Input) (aiseat.Decision, error) {
	panic("a policy with a bug")
}

func recovered(t *testing.T, where string) float64 {
	t.Helper()
	return metricstest.Value(t, "cmdctrl_panics_recovered_total", map[string]string{"where": where})
}

// A policy that panics is a policy that failed: the seat plays its
// fallback, and the table is not charged for it.
func TestPolicyPanicPlaysTheFallback(t *testing.T) {
	t.Cleanup(contain.Enable())
	room := newRoom(t, 2, 1)
	before := recovered(t, metrics.PanicPolicy)
	for _, p := range room.Game.Seats {
		startBot(t, context.Background(), room, p.ID, buggyPolicy{}, aiseat.Config{}, nil, testLogger())
	}
	waitFor(t, "both bots to keep their hands", func() bool {
		return handKept(room.Game, room.Game.Seats[0].ID) && handKept(room.Game, room.Game.Seats[1].ID)
	})
	if recovered(t, metrics.PanicPolicy) <= before {
		t.Error("the policy's panics were not counted")
	}
	if room.ClosedByPanic() {
		t.Error("the table was closed for a policy's panic")
	}
}

type buggyBroadcaster struct{}

func (buggyBroadcaster) BroadcastState(uuid.UUID, uint64, protocol.GameView) {
	panic("a broadcast with a bug")
}

// A panic on the bot's goroutine, outside the room's lock, is retried and charged, so a
// table whose bot can never answer closes rather than hangs, and the
// other table's bots play on.
func TestRunnerPanicClosesItsTableOnly(t *testing.T) {
	t.Cleanup(contain.Enable())
	t.Cleanup(aiseat.SetPanicRetryWaitForTest(time.Millisecond))
	bad, good := newRoom(t, 2, 1), newRoom(t, 2, 2)
	before := recovered(t, metrics.PanicBot)
	// Seat 0 plays itself, so seat 1 is owed a move often enough.
	startBot(t, context.Background(), bad, bad.Game.Seats[0].ID, &scripted{}, aiseat.Config{}, nil, testLogger())
	r := startBot(t, context.Background(), bad, bad.Game.Seats[1].ID, &scripted{}, aiseat.Config{}, buggyBroadcaster{}, testLogger())
	waitForRunner(t, "the bad table's runner", r)
	if !bad.ClosedByPanic() {
		t.Error("the bad table is still open")
	}
	if recovered(t, metrics.PanicBot) <= before {
		t.Error("the runner's panics were not counted")
	}

	for _, p := range good.Game.Seats {
		startBot(t, context.Background(), good, p.ID, &scripted{}, aiseat.Config{}, nil, testLogger())
	}
	seq := good.Seq()
	waitFor(t, "the good table to be played", func() bool { return good.Seq() >= seq+4 })
	if good.ClosedByPanic() || good.Game.CurrentState() == game.StateLobby {
		t.Error("the good table did not play on")
	}
}
