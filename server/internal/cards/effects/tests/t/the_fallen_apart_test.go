package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const fallenApartOracle = "bf622291-d6c5-4a8c-b3c3-81d73b6306f7"

func TestFallenApartRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(fallenApartOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registration: %+v", spec)
	}
}

func fallenApartScene(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "The Fallen Apart", TypeLine: "Creature — Zombie",
		OracleID: fallenApartOracle, Power: 4, Toughness: 40, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, id
}

func fallenApartHit(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(uuid.New(), id, 1) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
}

func fallenApartParts(g *game.Game, id uuid.UUID) (arms, legs int) {
	c, _ := effectstest.BattlefieldCard(g, id)
	return c.Counters["arm"], c.Counters["leg"]
}

func TestFallenApartEntersWithTwoArmsAndTwoLegs(t *testing.T) {
	g, _, id := fallenApartScene(t)
	if arms, legs := fallenApartParts(g, id); arms != 2 || legs != 2 {
		t.Fatalf("arms %d legs %d, want 2 and 2", arms, legs)
	}
	if r := effectstest.RestrictionsOf(t, g, id); r&(game.CantAttack|game.CantBlock) != 0 {
		t.Errorf("a whole creature is restricted: %v", r)
	}
}

func TestFallenApartLosesAnArmOrALegPerDamageAndCannotActWithoutThem(t *testing.T) {
	g, me, id := fallenApartScene(t)
	// Two hits, the controller takes both legs.
	for i := 0; i < 2; i++ {
		fallenApartHit(t, g, id)
		effectstest.AnswerOptionPick(t, g, me.ID, 1) // "Remove a leg"
		effectstest.PassPriorityAroundTable(t, g)
	}
	if arms, legs := fallenApartParts(g, id); arms != 2 || legs != 0 {
		t.Fatalf("arms %d legs %d, want 2 and 0", arms, legs)
	}
	r := effectstest.RestrictionsOf(t, g, id)
	if r&game.CantAttack == 0 {
		t.Error("it can attack with no legs")
	}
	if r&game.CantBlock != 0 {
		t.Error("it can't block while it still has arms")
	}
	// With no choice left (only arms), the next two hits take the arms without asking.
	fallenApartHit(t, g, id)
	fallenApartHit(t, g, id)
	if arms, legs := fallenApartParts(g, id); arms != 0 || legs != 0 {
		t.Fatalf("arms %d legs %d, want none", arms, legs)
	}
	r = effectstest.RestrictionsOf(t, g, id)
	if r&game.CantBlock == 0 || r&game.CantAttack == 0 {
		t.Errorf("restrictions %v, want both can't attack and can't block", r)
	}
	// A third hit with nothing to remove does nothing and does not fail.
	fallenApartHit(t, g, id)
}

func TestFallenApartCanStillBlockWithoutLegsAndAttackWithoutArms(t *testing.T) {
	g, me, id := fallenApartScene(t)
	for i := 0; i < 2; i++ {
		fallenApartHit(t, g, id)
		effectstest.AnswerOptionPick(t, g, me.ID, 0) // "Remove an arm"
		effectstest.PassPriorityAroundTable(t, g)
	}
	r := effectstest.RestrictionsOf(t, g, id)
	if r&game.CantBlock == 0 || r&game.CantAttack != 0 {
		t.Errorf("restrictions %v, want can't block only", r)
	}
}
