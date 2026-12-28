package testsbr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cleanup_discard_order_test.go — the hand-size discard comes first (CR
// 514.1), and "until end of turn" and "this turn" effects end second
// (CR 514.2), so the discard happens under them.

// "If a card would be put into your graveyard from anywhere this turn,
// exile that card instead."
func TestYawgmothsWillExilesTheHandSizeDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "Yawgmoth's Will", "Sorcery", "322f0459-f394-44f0-977b-55fd0cbe0712", nil)
	effectstest.PassPriorityAroundTable(t, g)

	pitch := cleanupDiscard(t, g, 0, game.NewCard("Pitched Card", me.ID))

	if !g.Exile.Contains(pitch) || me.Graveyard.Contains(pitch) {
		t.Errorf("the discarded card: in exile %v, in the graveyard %v; want it exiled",
			g.Exile.Contains(pitch), me.Graveyard.Contains(pitch))
	}
}

// Act of Treason's control lasts until after the discard, so the stolen
// Mako's "whenever you discard one or more cards" is its thief's.
func TestAStolenMaraudingMakoSeesItsThiefsHandSizeDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mako := seedWatcher(g, opp, "Marauding Mako", oracleMaraudingMako, "Creature — Shark Pirate", 1, 1)
	effectstest.CastCatalogSpell(t, g, "Act of Treason", "Sorcery", "9d08af23-9f4a-4097-9abc-3b17475ab744",
		[]game.TargetRef{{Kind: game.TargetCard, ID: mako}})
	effectstest.PassPriorityAroundTable(t, g)

	cleanupDiscard(t, g, 0, game.NewCard("Pitched Card", me.ID))

	trig := effectstest.TriggerOnStack(g, mako)
	if trig == nil {
		t.Fatalf("the Mako did not trigger on the discard (seat %d, %s)", g.Turn.ActiveSeat, g.Turn.Step)
	}
	if trig.Controller != me.ID {
		t.Errorf("the trigger is not its thief's")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterOnBattlefieldCard(g, mako, "+1/+1"); n != 1 {
		t.Errorf("+1/+1 counters = %d, want 1", n)
	}
	if c := effectstest.BattlefieldIDsNamed(g, "Marauding Mako"); len(c) != 1 {
		t.Fatalf("the Mako is gone")
	}
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == mako && c.Effective().Controller != opp.ID && c.Controller != opp.ID {
			t.Errorf("the Mako did not go back to its owner")
		}
	}
}
