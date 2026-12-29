package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// counter_spent_test.go is #9957: ADR 0246's Windgrace position (three
// Islands open, six cards, one counter seen) reads a 43% chance that the
// azorius seat holds a counter. In bot302's 52 heuristic games a held
// counter met the bot's key spell about a third as often as that, so with
// CounterRiskSpent on the commander is cast; off, it waits as before.
func TestCounterRiskIsTheShareSpent(t *testing.T) {
	spent := func(on bool) *heuristic.Policy {
		c := heuristic.DefaultConfig()
		c.CounterRiskSpent = on
		return heuristic.NewWithConfig(c)
	}
	for _, tc := range []struct {
		name    string
		tab     waryTable
		on, off string // "" is the pass
	}{
		{"one counter seen, six cards", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1}, "Cast Lord Windgrace", ""},
		{"with a bait in hand", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, bait: true}, "Cast Lord Windgrace", "Cast Grizzly Bears"},
		{"three counters seen, seven cards", waryTable{openIslands: 3, oppHand: 7, oppBlue: true, seen: 3}, "Cast Lord Windgrace", ""},
		{"Islands tapped", waryTable{tappedIslands: 3, oppHand: 6, oppBlue: true, seen: 1}, "Cast Lord Windgrace", "Cast Lord Windgrace"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.tab.input(t)
			d := decide(t, spent(true), in)
			if got := chose(t, in, d); !matches(got, tc.on) {
				t.Errorf("on: chose %q (%s), want %q", got, d.Reason, orPass(tc.on))
			}
			d = decide(t, spent(false), in)
			if got := chose(t, in, d); !matches(got, tc.off) {
				t.Errorf("off: chose %q (%s), want %q", got, d.Reason, orPass(tc.off))
			}
		})
	}
	if !heuristic.DefaultConfig().CounterRiskSpent {
		t.Error("DefaultConfig must turn CounterRiskSpent on")
	}
	if heuristic.BaselineConfig().CounterRiskSpent {
		t.Error("BaselineConfig must leave CounterRiskSpent off")
	}
}
