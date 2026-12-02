package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const anthemOfRakdosOracle = "aba0f637-2d8d-43df-9002-08541ab42944"

// Each attacking creature you control gets +2/+0 and costs you 1 life; the
// replacement is off while you hold a card.
func TestAnthemOfRakdosPumpsEachAttackerAndHurtsYouOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	me.Hand.Cards = nil
	effectstest.HandCardForTest(me, "Spare", "Instant", "")
	effectstest.B12Push(g, me.ID, "Anthem of Rakdos", "Enchantment", anthemOfRakdosOracle, 0, 0)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 3, 3)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 1, 1)
	bystander := effectstest.PushVanillaCreature(g, me.ID, "Home", 2, 2)
	life, oppLife := me.Life, opp.Life
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-2 {
		t.Errorf("life %d, want %d: one damage per attacking creature", me.Life, life-2)
	}
	if got := effectstest.EffectivePower(t, g, a); got != 5 {
		t.Errorf("A power %d, want 5", got)
	}
	if got := effectstest.EffectivePower(t, g, b); got != 3 {
		t.Errorf("B power %d, want 3", got)
	}
	if got := effectstest.EffectivePower(t, g, bystander); got != 2 {
		t.Errorf("a creature that did not attack has power %d, want 2", got)
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if opp.Life != oppLife-8 {
		t.Errorf("opponent life %d, want %d: no doubling with a card in hand", opp.Life, oppLife-8)
	}
}

func TestAnthemOfRakdosHellbentDoublesDamageFromYourSources(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	me.Hand.Cards = nil
	effectstest.B12Push(g, me.ID, "Anthem of Rakdos", "Enchantment", anthemOfRakdosOracle, 0, 0)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 3, 3)
	life, oppLife := me.Life, opp.Life
	effectstest.DeclareAttack(t, g, opp.ID, a)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-2 {
		t.Errorf("life %d, want %d: the Anthem's own 1 damage is doubled while hellbent", me.Life, life-2)
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if opp.Life != oppLife-10 {
		t.Errorf("opponent life %d, want %d: 5 damage doubled", opp.Life, oppLife-10)
	}
}

// A source an opponent controls is not doubled.
func TestAnthemOfRakdosHellbentIgnoresOpponentsSources(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	me.Hand.Cards = nil
	opp.Hand.Cards = nil
	effectstest.B12Push(g, opp.ID, "Anthem of Rakdos", "Enchantment", anthemOfRakdosOracle, 0, 0)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 3, 3)
	oppLife := opp.Life
	effectstest.DeclareAttack(t, g, opp.ID, a)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if opp.Life != oppLife-3 {
		t.Errorf("opponent life %d, want %d: my attacker is not a source the Anthem's controller controls, and its trigger is not mine", opp.Life, oppLife-3)
	}
}
