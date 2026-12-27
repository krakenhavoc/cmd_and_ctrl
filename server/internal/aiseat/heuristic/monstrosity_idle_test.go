package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8679 (data125): a monstrous Hydra Broodmaster's "Monstrosity X." does nothing
// (CR 701.37b), but in an opponent's upkeep it was priced +5.30 and
// taken for X=8, three times in one game (seed 12500403, turns 35, 37
// and 39). The window skips sourceCounterValue's counter price, and its
// monstrous check with it, so the row fell back to its X-scaled flat.
func TestMonstrousRowIdleInEveryWindow(t *testing.T) {
	for _, w := range []struct {
		name   string
		active int
		step   string
	}{
		{"own main", 0, "precombat_main"},
		{"opponent's upkeep", 1, "upkeep"},
		{"opponent's main", 1, "precombat_main"},
		{"opponent's end step", 1, "end"},
	} {
		src := broodmaster(cardID(1), true)
		src.Tapped = true
		board := append(forests(17, 40), src)
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40))},
			withBattlefield(board...), withTurn(9, w.active, w.step))
		v.Turn.PriorityHolder = 0
		moves := []legal.Move{passMove(0), monstrosityXMove(t, cardID(1), 8)}
		got, pass := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, heuristic.New(), v, 0, moves...)
		if got >= pass {
			t.Errorf("%s: Monstrosity X=8 on a monstrous creature scored %.2f, passing %.2f: want below passing", w.name, got, pass)
		}
		if w.name == "opponent's upkeep" {
			off := heuristic.DefaultConfig()
			off.MonstrousIdleEveryWindow = false
			if old := valueOf(t, heuristic.NewWithConfig(off), v, 1, moves...); old <= pass {
				t.Errorf("with MonstrousIdleEveryWindow off the row scored %.2f, passing %.2f: the test shows nothing", old, pass)
			}
		}
	}
}
