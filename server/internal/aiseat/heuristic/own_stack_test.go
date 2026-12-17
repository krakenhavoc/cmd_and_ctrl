package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_stack_test.go — Config.ExileOnceOnStack: a graveyard exile at a
// card the bot's own stack item already targets is worth nothing. The
// round-11 self-play scan had Scavenging Ooze's exile stacked 27 times at
// one Cathar Commando in an opponent's upkeep (B 13101 turn 7).

// sashOnStack is seat 0's pending Lion Sash exile at card target.
func sashOnStack(target string) protocol.StackItemView {
	return protocol.StackItemView{
		ID: "item-sash", Kind: "activated", Controller: seatID(0).String(),
		SourceCardID: cardID(1), Label: sashRow,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target}},
	}
}

func TestExileOnceOnStackPassesOnACardItAlreadyExiles(t *testing.T) {
	v := sinkBoard("upkeep", 1)
	withStackItems(sashOnStack(cardID(30)))(&v)
	titan := sashMove(t, cardID(1), cardID(30), "Opposing Titan")
	in := input(0, v, passMove(0), titan)
	old := withConfig(func(c *heuristic.Config) { c.ExileOnceOnStack = false })
	if got := chose(t, in, decide(t, old, in)); got != titan.Label {
		t.Fatalf("back-out chose %q; want it to reproduce the stacked exile", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%s); want a pass: the item on the stack already exiles the Titan", got, d.Reason)
	}
}

func TestExileOnceOnStackTakesAnotherCard(t *testing.T) {
	v := sinkBoard("upkeep", 1)
	withStackItems(sashOnStack(cardID(30)))(&v)
	titan := sashMove(t, cardID(1), cardID(30), "Opposing Titan")
	mountain := sashMove(t, cardID(1), cardID(32), "Opposing Mountain")
	in := input(0, v, passMove(0), titan, mountain)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == titan.Label {
		t.Errorf("chose %q; want anything but the card already on its way out", got)
	}
	if v := rankValue(t, heuristic.New(), in, titan.Label); v > 0 {
		t.Errorf("Titan priced %+.2f; want no more than its mana's cost", v)
	}
}
