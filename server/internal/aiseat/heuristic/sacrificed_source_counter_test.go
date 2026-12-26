package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrificed_source_counter_test.go is #7837: Carrion Feeder's
// "Sacrifice a creature: put a +1/+1 counter on this creature" offered
// sacrificing Carrion Feeder itself.

const feederLabel = "Sacrifice a creature: put a +1/+1 counter on this creature"

// declaredFeeder is Carrion Feeder as the catalog declares it: the row's
// counter on its source, and a sacrifice of "a creature".
func declaredFeeder(id string) protocol.CardView {
	c := feeder(id, 0)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: feederLabel, SacrificeLabel: "a creature",
		Purpose: &protocol.PurposeView{SourceCounters: 1}}}
	return c
}

// feederBoard is seed 796300100's turn 5: seat 0's own precombat main,
// the stack empty, Carrion Feeder beside Blood Artist, offered to
// sacrifice either of them or to pass.
func feederBoard(t *testing.T) aiseat.Input {
	t.Helper()
	feed := declaredFeeder(cardID(1))
	artist := drainer(cardID(2), 0, "Blood Artist", 0, 1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(swamps(4, 40), feed, artist)...), withTurn(5, 0, "precombat_main"))
	v.Seats[0].Life = 17
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		sacMove(t, 0, cardID(1), "Carrion Feeder: "+feederLabel+" (sacrificing Carrion Feeder)", cardID(1)),
		sacMove(t, 0, cardID(1), "Carrion Feeder: "+feederLabel+" (sacrificing Blood Artist)", cardID(2)))
}

func TestCarrionFeederDoesNotSacrificeItselfForItsOwnCounter(t *testing.T) {
	in := feederBoard(t)
	self := "Carrion Feeder: " + feederLabel + " (sacrificing Carrion Feeder)"
	d := decide(t, heuristic.New(), in)
	t.Logf("self %.2f, chose %q (%s)", rankValue(t, heuristic.New(), in, self), in.Moves[d.Index].Label, d.Reason)
	if in.Moves[d.Index].Label == self {
		t.Errorf("the heuristic sacrificed Carrion Feeder to put a counter on Carrion Feeder (%s)", d.Reason)
	}
	if v := rankValue(t, heuristic.New(), in, self); v >= 0 {
		t.Errorf("the self-sacrifice is priced %.2f, want below a pass", v)
	}
	off := heuristic.DefaultConfig()
	off.SourceCounterSkipsSacrificedSource = false
	// bot192 (KeepLastOutlet) charges the last outlet's sacrifice of
	// itself beside Blood Artist too: off as well, to isolate #7837.
	off.KeepLastOutlet = false
	if v := rankValue(t, heuristic.NewWithConfig(off), in, self); v <= 0 {
		t.Errorf("with SourceCounterSkipsSacrificedSource off the self-sacrifice is priced %.2f; the test no longer shows the difference", v)
	}
}

// The counter on a source that stays is priced as before: sacrificing
// Blood Artist still counts Feeder's counter.
func TestCarrionFeederStillPricesTheCounterWhenItStays(t *testing.T) {
	in := feederBoard(t)
	other := "Carrion Feeder: " + feederLabel + " (sacrificing Blood Artist)"
	on := rankValue(t, heuristic.New(), in, other)
	off := heuristic.DefaultConfig()
	off.SourceCounterSkipsSacrificedSource = false
	if got := rankValue(t, heuristic.NewWithConfig(off), in, other); got != on {
		t.Errorf("sacrificing Blood Artist is priced %.2f with the switch and %.2f without; want the same", on, got)
	}
}
