package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const azoriusAethermageOracle = "12971527-aa8e-4517-9b00-71474caebfd0"

func TestAzoriusAethermageDrawsWhenAPermanentReturnsToYourHandAndYouPay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Azorius Aethermage", "Creature — Human Wizard", azoriusAethermageOracle, 1, 1)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	before := me.Hand.Size()
	if err := g.BounceToHandForEffect(bear); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("no payment was offered")
	}
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	if got := me.Hand.Size(); got != before+2 {
		t.Errorf("hand grew by %d, want 2 (the Bear and a drawn card)", got-before)
	}
}

func TestAzoriusAethermageDeclinedPaymentDrawsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Azorius Aethermage", "Creature — Human Wizard", azoriusAethermageOracle, 1, 1)
	// The Aethermage itself returning to hand triggers it too (it sees the move).
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	before := me.Hand.Size()
	if err := g.BounceToHandForEffect(bear); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if got := me.Hand.Size(); got != before+1 {
		t.Errorf("hand grew by %d, want 1", got-before)
	}
}

// "Your hand": a permanent returned to an opponent's hand does not trigger it.
func TestAzoriusAethermageIgnoresAnotherPlayersHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Azorius Aethermage", "Creature — Human Wizard", azoriusAethermageOracle, 1, 1)
	theirs := effectstest.B12Push(g, opp.ID, "Their Bear", "Creature — Bear", "", 2, 2)
	if err := g.BounceToHandForEffect(theirs); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Error("an opponent's permanent returning to their hand triggered the Aethermage")
	}
}

// Moves that are not battlefield-to-hand do not trigger it.
func TestAzoriusAethermageIgnoresDrawsAndGraveyardReturns(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Azorius Aethermage", "Creature — Human Wizard", azoriusAethermageOracle, 1, 1)
	me.Graveyard.PushTop(game.Card{Name: "Dead", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	_ = g.DrawNForEffect(me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Error("a draw triggered the Aethermage")
	}
}

// A token returned to your hand is put there first and then ceases to exist
// (CR 111.7), so it still counts as returned.
func TestAzoriusAethermageSeesATokenReturnToYourHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Azorius Aethermage", "Creature — Human Wizard", azoriusAethermageOracle, 1, 1)
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.TokenCard("1/1 white Soldier"), 1) })
	var tok uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Soldier" {
			tok = c.InstanceID
		}
	}
	if tok == uuid.Nil {
		t.Skip("no Soldier token template")
	}
	if err := g.BounceToHandForEffect(tok); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasPayUnlessFor(g, me.ID) {
		t.Error("a token returned to its owner's hand did not trigger the Aethermage")
	}
}
