package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// ward_keyword_test.go is #7534's Config.WardCostReadsRow
// (ward_targets.go), from #3615 judged48.

// TestABareWardKeywordReadsItsRow builds the warded creature as a game
// view does: the bare "ward" keyword in Abilities beside the "Ward {N}"
// row (Octavia, Living Thesis in judged48's seed 7585302). With the switch
// the cost comes from the row, so with no mana the trigger goes at the
// Bear, as #6896's row-only case does; with three lands it is payable.
// Off, the bare keyword reads as a ward with no cost and the Watcher is
// picked whatever the mana.
func TestABareWardKeywordReadsItsRow(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.WardCostReadsRow = false
	for _, tc := range []struct {
		name    string
		lands   int
		on, was string
	}{
		{"ward {3}, no mana", 0, "at the Bear", "at the Watcher"},
		{"ward {3}, three lands", 3, "at the Watcher", "at the Watcher"},
	} {
		warded, plain, view := wardPick(t, "Ward {3}", tc.lands)
		for i := range view.Battlefield.Cards {
			if view.Battlefield.Cards[i].InstanceID == warded.InstanceID {
				view.Battlefield.Cards[i].Abilities = []string{"ward"}
			}
		}
		in := input(0, view,
			choiceMove(t, 0, "pick", "at the Watcher", map[string]any{"target": cardTarget(warded.InstanceID)}),
			choiceMove(t, 0, "pick", "at the Bear", map[string]any{"target": cardTarget(plain.InstanceID)}),
		)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.on {
			t.Errorf("%s: the heuristic chose %q, want %q", tc.name, got, tc.on)
		}
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != tc.was {
			t.Errorf("%s: with WardCostReadsRow off the heuristic chose %q, want %q", tc.name, got, tc.was)
		}
	}
}
