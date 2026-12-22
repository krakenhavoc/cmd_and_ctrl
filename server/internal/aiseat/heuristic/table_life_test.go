package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// table_life_test.go pins #7192: the life bars follow the table's
// starting life.

// chumpIndex is what the bot answers on life at a table starting on
// start: a 1/1 may block one of two attackers, a 5/3 or a 2/2 beside it,
// for 7 unblocked (gr-gr 200111 T5, 12 facing 7). 1 is the chump.
func chumpIndex(t *testing.T, cfg func(*heuristic.Config), start, life int) int {
	t.Helper()
	big, small := cardID(20), cardID(21)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(start))},
		withBattlefield(
			creature(cardID(1), 0, "Fanatical Firebrand", 1, 1),
			creature(big, 1, "Goblin Boarders", 5, 3, attacking(0)),
			creature(small, 1, "Raging Redcap", 2, 2, attacking(0)),
		), withTurn(5, 1, "declare_blockers"))
	v.Settings = &protocol.TableSettingsView{StartingLife: start}
	c := heuristic.DefaultConfig()
	if cfg != nil {
		cfg(&c)
	}
	i, why := decideOn(t, heuristic.NewWithConfig(c), v, passMove(0), blockMove(t, 0, cardID(1), big))
	t.Logf("start %d, life %d: move %d (%s)", start, life, i, why)
	return i
}

// TestNoEarlyChumpAtATwentyLifeTable: on 12 facing 7 the 1/1 stays home;
// on 8 facing 7 it chumps. The back-out chumps in both, and a 40-life
// table answers as it did.
func TestNoEarlyChumpAtATwentyLifeTable(t *testing.T) {
	off := func(c *heuristic.Config) { c.ScaleLifeToTable = false }
	if i := chumpIndex(t, nil, 20, 12); i != 0 {
		t.Error("on 12 of 20 facing 7 the bot chumped")
	}
	if i := chumpIndex(t, off, 20, 12); i != 1 {
		t.Error("back-out: on 12 of 20 facing 7 the bot kept the 1/1 home; want the chump, as recorded")
	}
	if i := chumpIndex(t, nil, 20, 8); i != 1 {
		t.Error("on 8 of 20 facing 7 the bot took the hit")
	}
	for _, life := range []int{8, 12, 20} {
		if on, was := chumpIndex(t, nil, 40, life), chumpIndex(t, off, 40, life); on != was {
			t.Errorf("at a 40-life table on %d: move %d, was %d", life, on, was)
		}
	}
}
