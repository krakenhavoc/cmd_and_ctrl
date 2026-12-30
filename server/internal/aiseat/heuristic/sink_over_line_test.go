package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #10204 (sink_over_line.go): Bristly Bill's doubling is worth more than
// the Wurm, and the Wurm spends all seven Forests, so the doubling goes
// first. With twelve Forests the Wurm leaves five, the doubling's cost,
// and the doubling is the casts' leftover again.
func TestSinkOverLineBeforeAFixedCostCast(t *testing.T) {
	board := func(lands int) (protocol.GameView, []legal.Move) {
		hydra := creature(cardID(2), 0, "Hydra", 4, 4)
		hydra.Counters = map[string]int{"+1/+1": 4}
		wurm := creature(cardID(5), 0, "Wurm", 6, 6)
		wurm.ManaCost = "{5}{G}{G}"
		v := newView([]protocol.PlayerView{newSeat(0, withHand(wurm)), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
			withBattlefield(append(forests(lands, 40), bristlyBill(cardID(1), 4), hydra)...), withTurn(9, 0, "precombat_main"))
		return v, []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Wurm"), activateMove(t, 0, cardID(1), billDouble, nil)}
	}
	off := heuristic.DefaultConfig()
	off.KillSinkFirst = false
	v, moves := board(7)
	if got := chosen(t, heuristic.New(), v, moves...); got != billDouble {
		t.Errorf("seven Forests: chose %q, want the doubling before the Wurm", got)
	}
	if got := chosen(t, heuristic.NewWithConfig(off), v, moves...); got != "Cast Wurm" {
		t.Errorf("seven Forests, KillSinkFirst off: chose %q, want the Wurm (sink last)", got)
	}
	v, moves = board(12)
	if got := chosen(t, heuristic.New(), v, moves...); got != "Cast Wurm" {
		t.Errorf("twelve Forests: chose %q, want the Wurm first, the doubling after it", got)
	}
}
