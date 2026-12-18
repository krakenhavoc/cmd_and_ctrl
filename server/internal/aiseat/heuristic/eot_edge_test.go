package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// eot_edge_test.go is #6593's Config.EndStepDrawEdge: holding a draw
// instant's mana for the end step before the bot's turn is worth more
// than casting it in the bot's own main phase, so a creature of about
// the draw's price no longer taps the bot out around it.

func noEOTEdge() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.EndStepDrawEdge = 0
	return heuristic.NewWithConfig(c)
}

// eotEdgeTable is the bot's own main phase with four Mountains, the
// land drop made, Fact or Fiction and a four-mana creature of `power`
// in hand, against three opponents with cards in hand.
func eotEdgeTable(t *testing.T, power int) aiseat.Input {
	t.Helper()
	in := eotTable(t, 4, 0, "precombat_main", landPlayed(1))
	body := creature(cardID(21), 0, "Beast", power, power, func(c *protocol.CardView) { c.ManaCost = "{3}{R}" })
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, body)
	in.View.Seats[0].Hand.Count++
	in.Moves = append(in.Moves, castMove(t, 0, body.InstanceID, "Cast Beast"))
	return in
}

// A 3/3 for four is worth less than Fact or Fiction cast in the end step
// before the bot's turn: the mana stays open. Priced at exactly its
// main-phase cast (+1.80), the draw lost to the 3/3 (+2.71).
func TestDrawInstantHeldOverACreatureOfItsPrice(t *testing.T) {
	in := eotEdgeTable(t, 3)
	if got := chose(t, in, decide(t, noEOTEdge(), in)); got != "Cast Beast" {
		t.Fatalf("without the edge the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold up: 4 mana for Fact or Fiction") {
		t.Errorf("chose %q (%q), want a pass that holds up Fact or Fiction", got, d.Reason)
	}
}

// A 4/4 for four is still worth more: the edge does not hold the draw
// over every creature.
func TestDrawInstantGivesWayToABetterCreature(t *testing.T) {
	in := eotEdgeTable(t, 4)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Beast" {
		t.Errorf("chose %q, want the 4/4", got)
	}
}

func TestBaselineHasNoEndStepDrawEdge(t *testing.T) {
	if heuristic.BaselineConfig().EndStepDrawEdge != 0 {
		t.Error("BaselineConfig prices an end-step draw edge; it is the pre-S66 heuristic")
	}
	if heuristic.DefaultConfig().EndStepDrawEdge <= 0 {
		t.Error("DefaultConfig has no end-step draw edge")
	}
}
