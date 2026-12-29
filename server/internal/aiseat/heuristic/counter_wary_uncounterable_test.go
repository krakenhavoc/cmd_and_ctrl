package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// counter_wary_uncounterable_test.go is #9589: bot272's seed 2720307,
// turn 10, in small. Dragonlord Dromoka can't be countered, and the bot
// held it a turn into a blue seat's open Islands at 65% risk. Here the
// commander on offer carries the view's cant_be_countered mark, into
// #7978's table of three open Islands, six cards and a counter seen.

func uncounterablePolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterWarySkipsUncounterable = on
	c.CounterRiskSpent = false // the held chance is the risk here (#9957)
	return heuristic.NewWithConfig(c)
}

func TestUncounterableKeySpellIsNotHeld(t *testing.T) {
	for _, tc := range []struct {
		name    string
		tab     waryTable
		mark    bool
		on, off string
	}{
		{"can't be countered", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1}, true, "Cast Lord Windgrace", ""},
		{"can't be countered, a bait in hand", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, bait: true}, true, "Cast Lord Windgrace", "Cast Grizzly Bears"},
		{"no mark", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1}, false, "", ""},
		{"no mark, a bait in hand", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, bait: true}, false, "Cast Grizzly Bears", "Cast Grizzly Bears"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.tab.input(t)
			in.View.Seats[0].Command.Cards[0].CantBeCountered = tc.mark
			for _, on := range []bool{true, false} {
				want := tc.off
				if on {
					want = tc.on
				}
				d := decide(t, uncounterablePolicy(on), in)
				got := chose(t, in, d)
				t.Logf("on=%v: %q (%s)", on, got, d.Reason)
				if !matches(got, want) {
					t.Errorf("on=%v: chose %q (%s), want %q", on, got, d.Reason, orPass(want))
				}
			}
		})
	}
	if heuristic.BaselineConfig().CounterWarySkipsUncounterable {
		t.Fatal("BaselineConfig must leave CounterWarySkipsUncounterable off")
	}
	if !heuristic.DefaultConfig().CounterWarySkipsUncounterable {
		t.Fatal("DefaultConfig must have CounterWarySkipsUncounterable on")
	}
}
