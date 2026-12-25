package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_cap_counters_test.go covers Config.CommanderCapCounters
// (#8195): removal of an opposing commander counts the counters it loses.

func commanderCapCountersOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CommanderCapCounters = false
	return heuristic.NewWithConfig(c)
}

// grownValgavoth is seed 11600315's Valgavoth: a 4/4 flier grown to
// 12/12 by eight +1/+1 counters.
func grownValgavoth() protocol.CardView {
	c := creature(cardID(40), 1, "Valgavoth, Harrower of Souls", 12, 12, commander(), keywords("flying"), withCounters("+1/+1", 8))
	c.ManaCost = "{2}{B}{B}{R}{R}"
	return c
}

func TestRemovalCountsAGrownCommandersCounters(t *testing.T) {
	demon := creature(cardID(31), 1, "Demon of Fate's Design", 6, 6, keywords("flying", "trample"))
	in := vindicateWindow(t, nil, nil, grownValgavoth(), demon)
	const want = "Cast Vindicate targeting Valgavoth, Harrower of Souls"
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
		t.Errorf("chose %q, want Valgavoth: his eight counters don't come back", got)
	}
	if got := chose(t, in, decide(t, commanderCapCountersOff(), in)); got == want {
		t.Errorf("with the switch off it chose %q; the test no longer shows the difference", got)
	}
}

// A commander with no counters keeps the cap: the same Valgavoth at his
// printed 4/4 loses to the Demon either way.
func TestRemovalKeepsTheCapOnAFreshCommander(t *testing.T) {
	fresh := creature(cardID(40), 1, "Valgavoth, Harrower of Souls", 4, 4, commander(), keywords("flying"))
	fresh.ManaCost = "{2}{B}{B}{R}{R}"
	demon := creature(cardID(31), 1, "Demon of Fate's Design", 6, 6, keywords("flying", "trample"))
	in := vindicateWindow(t, nil, nil, fresh, demon)
	on, off := decide(t, heuristic.New(), in), decide(t, commanderCapCountersOff(), in)
	if on.Index != off.Index || on.Reason != off.Reason {
		t.Errorf("the cast moved from %q (%s) to %q (%s)", chose(t, in, off), off.Reason, chose(t, in, on), on.Reason)
	}
}
