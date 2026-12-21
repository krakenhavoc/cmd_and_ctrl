package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sink_hold_test.go is #6770's Config.SinkKeepsHeldMana: a mana sink
// does not spend the mana a held card needs.

func sinkSpendsHeld() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.SinkKeepsHeldMana = false })
}

// heldGraspSink is the seed 50406 shape cut down: an opponent's
// beginning of combat, Infernal Grasp held for Torbran (who is not in
// combat yet), Lion Sash's exile on offer, and lands that pay one or the
// other. extra adds that many more Swamps.
func heldGraspSink(t *testing.T, step string, extra int) aiseat.Input {
	t.Helper()
	torbran := creature(cardID(2), 1, "Torbran", 2, 4)
	grasp := spell(cardID(20), 0, "Infernal Grasp", "{1}{B}")
	grasp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	sash := lionSash(cardID(1))
	bf := []protocol.CardView{torbran, sash,
		manaLand(cardID(100), 0, "Swamp", "Basic Land — Swamp", "{B}"),
		manaLand(cardID(101), 0, "Plains", "Basic Land — Plains", "{W}"),
	}
	for i := 0; i < extra; i++ {
		bf = append(bf, manaLand(cardID(110+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(grasp)),
		newSeat(1, withHandCount(4), withGraveyard(creature(cardID(30), 1, "Opposing Titan", 6, 6))),
		newSeat(2, withHandCount(4)),
	}, withBattlefield(bf...), withTurn(9, 1, step))
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Grasp Torbran", cardTarget(torbran.InstanceID)),
		sashMove(t, cardID(1), cardID(30), "Opposing Titan"))
}

// Suspended Sentence was held through main phase 2, then Theater of
// Horrors' ping spent its mana in the next opponent's beginning of
// combat. Now the sink waits while it would leave the held removal
// uncastable.
func TestSinkKeepsHeldRemovalMana(t *testing.T) {
	in := heldGraspSink(t, "begin_combat", 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to keep Infernal Grasp's mana", got)
	}
	if got := chose(t, in, decide(t, sinkSpendsHeld(), in)); got != "Lion Sash: exile Opposing Titan" {
		t.Errorf("with SinkKeepsHeldMana off chose %q; the test no longer shows the difference", got)
	}
}

// With mana for both, the sink is taken and the Grasp's mana stays.
func TestSinkSpendsManaTheHoldDoesNotNeed(t *testing.T) {
	in := heldGraspSink(t, "begin_combat", 1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Lion Sash: exile Opposing Titan" {
		t.Errorf("chose %q, want the sink: two Swamps still cast Infernal Grasp", got)
	}
}
