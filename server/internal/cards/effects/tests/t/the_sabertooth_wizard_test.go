package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const sabertoothOracle = "374e71f6-a667-4a07-98c4-e1d4598acffd"

func sabertoothBoard(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	wiz := effectstest.PushCatalogPermanent(g, me.ID, "The Sabertooth Wizard", "Legendary Creature — Squirrel Wizard", sabertoothOracle, false)
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == wiz {
			g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 3, 2
		}
	}
	return g, me, opp, wiz
}

func sabertoothAttack(t *testing.T, g *game.Game, wiz, defender uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(wiz, defender); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

func sabertoothTreasures(g *game.Game, owner uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.Name == "Treasure" {
			n++
		}
	}
	return n
}

// The anthem counts legendary creatures you control whose name begins
// with "The" and pumps only legendary creatures: the Wizard and a second
// "The" legend make +2/+2 each; a nonlegendary creature gets nothing.
func TestTheSabertoothWizardPumpsLegendsPerTheLegend(t *testing.T) {
	g, me, _, wiz := sabertoothBoard(t)
	other := effectstest.PushCatalogPermanent(g, me.ID, "The Other Legend", "Legendary Creature — Bear", "", false)
	plain := effectstest.PushVanillaCreature(g, me.ID, "The Plain Bear", 2, 2)
	thelonite := effectstest.PushCatalogPermanent(g, me.ID, "Thelonite Legend", "Legendary Creature — Elf", "", false)
	if p := effectstest.CurrentPowerFor(t, g, wiz); p != 5 {
		t.Errorf("Wizard power = %d, want 3+2", p)
	}
	_ = other
	if p := effectstest.CurrentPowerFor(t, g, plain); p != 2 {
		t.Errorf("a nonlegendary creature has power %d, want 2", p)
	}
	if p := effectstest.CurrentPowerFor(t, g, thelonite); p != 3 {
		t.Errorf("Thelonite Legend is legendary and gets +2 (it does not count): power %d, want 1+2", p)
	}
}

// After the mill a "The" creature card is chosen; {W}{U}{B}{R}{G} is paid
// and it returns to the battlefield. No Treasure: a creature card could
// be chosen.
func TestTheSabertoothWizardPaysToReturnToTheBattlefield(t *testing.T) {
	g, me, opp, wiz := sabertoothBoard(t)
	dragon := effectstest.PushGraveyardCardTyped(me, "The Big Dragon", "Legendary Creature — Dragon")
	effectstest.PushGraveyardCardTyped(me, "Big Dragon", "Creature — Dragon")
	effectstest.AdvanceToMain(t, g)
	sabertoothAttack(t, g, wiz, opp.ID)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatal("the Wizard asks for a card")
	}
	if len(c.ChooseCards) != 1 || c.ChooseCards[0] != dragon {
		t.Fatalf("candidates = %v, want only The Big Dragon", c.ChooseCards)
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{dragon}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.B06AddMana(me, "W", "U", "B", "R", "G")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	if !g.Battlefield.Contains(dragon) {
		t.Fatal("paid: the card returns to the battlefield")
	}
	if n := sabertoothTreasures(g, me.ID); n != 0 {
		t.Errorf("%d Treasures; a creature card could be chosen", n)
	}
}

// Only a "The" planeswalker card: it is chosen and, unpaid, returns to the
// hand; the Treasure is still made, since no creature card could be chosen.
func TestTheSabertoothWizardPlaneswalkerOnlyReturnsToHandAndMakesATreasure(t *testing.T) {
	g, me, opp, wiz := sabertoothBoard(t)
	walker := effectstest.PushGraveyardCardTyped(me, "The Walker", "Legendary Planeswalker — Test")
	effectstest.AdvanceToMain(t, g)
	sabertoothAttack(t, g, wiz, opp.ID)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatal("a planeswalker card may still be chosen")
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{walker}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if !me.Hand.Contains(walker) {
		t.Fatal("not paid: the card returns to the hand")
	}
	if n := sabertoothTreasures(g, me.ID); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

// Nothing to choose: just the Treasure. The mill is the Wizard's power.
func TestTheSabertoothWizardMillsItsPowerAndMakesATreasureWithNothing(t *testing.T) {
	g, me, opp, wiz := sabertoothBoard(t)
	effectstest.AdvanceToMain(t, g)
	lib := me.Library.Size()
	sabertoothAttack(t, g, wiz, opp.ID)
	if got := lib - me.Library.Size(); got != 4 {
		t.Errorf("milled %d, want 4 (3 power +1 from itself)", got)
	}
	if effectstest.LatestChooseCardsFor(g, me.ID) != nil {
		t.Error("nothing to choose, yet a prompt opened")
	}
	if n := sabertoothTreasures(g, me.ID); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}
