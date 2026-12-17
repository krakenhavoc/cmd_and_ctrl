package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// land_hold_test.go — #6787: a hold in the turn's last main phase does
// not take the land drop with it. H 13700 round 12: Ancient Stone Idol
// (+16.12) held for the end step, a Mountain (+8.01) left in hand.

// flashAndLand is flashTable with a 7/7 flash creature for {2}{R}, worth
// more than the land drop, a Mountain in hand and the land drop unmade.
func flashAndLand(t *testing.T, step string) aiseat.Input {
	t.Helper()
	titan := creature(cardID(20), 0, "Flash Titan", 7, 7, keywords("flash"))
	titan.ManaCost = "{2}{R}"
	in := flashTable(t, titan, 0, step)
	in.Moves[1].Label = "Cast Flash Titan"
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, land(cardID(30), 0))
	in.View.Seats[0].Hand.Count++
	in.View.Seats[0].LandsPlayedThisTurn = 0
	in.Moves = append(in.Moves, landMove(t, 0, cardID(30)))
	return in
}

func TestLandDropIsPlayedBeforeAFlashHold(t *testing.T) {
	in := flashAndLand(t, "postcombat_main")
	off := withConfig(func(c *heuristic.Config) { c.LandBeforeHold = false })
	if got := chose(t, in, decide(t, off, in)); got != "Pass priority" {
		t.Fatalf("back-out chose %q; want it to reproduce the pass that loses the land drop", got)
	}
	d := decide(t, heuristic.New(), in)
	if in.Moves[d.Index].Kind != "land" {
		t.Errorf("chose %q (%s); want the land drop before the hold", chose(t, in, d), d.Reason)
	}
}

// In the first main phase a second one is still to come, so the rule
// leaves the decision alone.
func TestLandBeforeHoldOnlyInTheLastMainPhase(t *testing.T) {
	in := flashAndLand(t, "precombat_main")
	on, off := decide(t, heuristic.New(), in), decide(t, withConfig(func(c *heuristic.Config) { c.LandBeforeHold = false }), in)
	if on.Index != off.Index {
		t.Errorf("main 1: chose %q (%s), back-out %q; want the same decision", chose(t, in, on), on.Reason, chose(t, in, off))
	}
}
