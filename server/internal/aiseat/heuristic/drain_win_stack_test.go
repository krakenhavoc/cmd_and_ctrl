package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_win_stack_test.go pins Config.DrainWinCountsStack (#10358,
// drain_win_stack.go): seed 19100100's bot sacrificed Wurmcoil Engine and
// its commander into a stack whose drains had already won.

// waitingDrains is n of Blood Artist's (cardID(2)) drains waiting on the
// stack, each "each opponent loses 1".
func waitingDrains(n int, controller int) []protocol.StackItemView {
	var out []protocol.StackItemView
	for range n {
		out = append(out, protocol.StackItemView{Kind: "triggered", Controller: seatID(controller).String(),
			SourceCardID: cardID(2), Label: "Blood Artist — drain"})
	}
	return out
}

func TestADrainWinWaitsWhileTheStackHasWon(t *testing.T) {
	// At 10 the board's deaths win (TestNoDrainWinThatLeavesAnOpponent).
	v, moves := drainWinTable(t, 10)
	wantDrainWin(t, "nothing waiting", v, moves, true)

	// Ten drains of 1 waiting: the stack alone is lethal, so no sacrifice.
	v.StackItems = waitingDrains(10, 0)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if strings.Contains(why, "drain win") || strings.Contains(moves[i].Label, "sacrifice") {
		t.Errorf("ten drains waiting against 10 life: chose %q (%s), want no sacrifice", moves[i].Label, why)
	}
	off := withConfig(func(c *heuristic.Config) { c.DrainWinCountsStack = false })
	if _, why := decideOn(t, off, v, moves...); !strings.Contains(why, "drain win") {
		t.Errorf("switch off chose %q, want the old drain win; the test no longer shows the difference", why)
	}

	// Pending triggers count the same as the stack.
	v.StackItems, v.PendingTriggers = nil, waitingDrains(10, 0)
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain win") {
		t.Errorf("ten drains pending: %s, want no sacrifice", why)
	}

	// One short, the line goes on.
	v.StackItems, v.PendingTriggers = waitingDrains(9, 0), nil
	wantDrainWin(t, "nine drains waiting against 10", v, moves, true)

	// The opponent's own drains on the stack are not the bot's.
	v.StackItems = waitingDrains(10, 1)
	wantDrainWin(t, "ten of the opponent's triggers", v, moves, true)

	// A waiting trigger whose label names no drain row of its source
	// counts nothing.
	v.StackItems = waitingDrains(10, 0)
	for i := range v.StackItems {
		v.StackItems[i].Label = "Blood Artist — something else"
	}
	wantDrainWin(t, "ten unmatched triggers", v, moves, true)
}
