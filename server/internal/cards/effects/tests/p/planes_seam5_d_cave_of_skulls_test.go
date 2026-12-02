package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam5_d_cave_of_skulls_test.go — The Cave of Skulls (Doctor Who,
// #5473, S82 GAP5 seams group D).

var seam5CaveOfSkulls = effectstest.PlaneFixture{Oracle: "6ad7027a-5f13-4833-bb88-879ba8830720", Name: "The Cave of Skulls", TypeLine: "Plane — Earth"}

const seam5CaveScavengeRef = "grant:the-cave-of-skulls/scavenge:0:0"

func TestSeam5CaveOfSkullsIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, seam5CaveOfSkulls)
}

func seam5DeadCreature(p *game.Player, name, cost string, power int) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Bear", ManaCost: cost, Power: power, Toughness: 2, Owner: p.ID, Controller: p.ID})
	return id
}

func TestSeam5CaveOfSkullsGivesYourCreatureCardsScavengeAtTheirManaCost(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5CaveOfSkulls)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var dead, theirs, sorcery uuid.UUID
	g.WithWriteLock(func() {
		dead = seam5DeadCreature(me, "Dead Bear", "{1}{G}", 3)
		theirs = seam5DeadCreature(opp, "Their Bear", "{G}", 2)
	})
	sorcery = effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Ritual", "Sorcery")
	target := effectstest.B12Creature(g, opp.ID, "Target", "Creature — Ogre", 1, 1)

	// Too little mana: the cost is the card's mana cost, {1}{G}.
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.ActivateCatalogAbility(me.ID, dead, 0, game.ActivateAbilityParams{
		Strict: true, Ref: seam5CaveScavengeRef, Targets: effectstest.CardTarget(target),
	}); err == nil {
		t.Fatal("scavenged for less than the card's mana cost")
	}
	if err := g.ActivateCatalogAbility(me.ID, sorcery, 0, game.ActivateAbilityParams{
		Strict: true, Ref: seam5CaveScavengeRef, Targets: effectstest.CardTarget(target),
	}); err == nil {
		t.Fatal("a noncreature card has scavenge")
	}
	if err := g.ActivateCatalogAbility(opp.ID, theirs, 0, game.ActivateAbilityParams{
		Strict: true, Ref: seam5CaveScavengeRef, Targets: effectstest.CardTarget(target),
	}); err == nil {
		t.Fatal("a player who is not the planar controller has scavenge from the plane")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, dead, 0, game.ActivateAbilityParams{
		Strict: true, Ref: seam5CaveScavengeRef, Targets: effectstest.CardTarget(target),
	}); err != nil {
		t.Fatalf("scavenge for the card's mana cost: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterOn(g, target, game.CounterPlusOne); got != 3 {
		t.Errorf("target has %d +1/+1 counters, want 3 (the exiled card's power)", got)
	}
	if !g.Exile.Contains(dead) {
		t.Error("the scavenged card was not exiled")
	}
}

func TestSeam5CaveOfSkullsGrantEndsWhenThePlaneGoesFaceDown(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5CaveOfSkulls)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	var dead uuid.UUID
	g.WithWriteLock(func() {
		dead = seam5DeadCreature(me, "Dead Bear", "{G}", 2)
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	target := effectstest.B12Creature(g, me.ID, "Target", "Creature — Ogre", 1, 1)
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.ActivateCatalogAbility(me.ID, dead, 0, game.ActivateAbilityParams{
		Strict: true, Ref: seam5CaveScavengeRef, Targets: effectstest.CardTarget(target),
	}); err == nil {
		t.Fatal("scavenge granted by a plane that has been planeswalked away from")
	}
}

func TestSeam5CaveOfSkullsChaosMakesTwoWarriors(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5CaveOfSkulls)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Warrior"); n != 0 {
		t.Fatalf("%d Warriors after a blank roll, want 0", n)
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Warrior" && c.Controller == me.ID && c.Power == 1 && c.Toughness == 1 && c.HasColor("W") {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d 1/1 white Warriors, want 2", n)
	}
}
