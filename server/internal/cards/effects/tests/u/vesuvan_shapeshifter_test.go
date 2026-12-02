package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const vesuvanShapeshifterOracle = "ec577886-fb25-455b-9c3d-5fd610959436"

func TestVesuvanShapeshifterIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(vesuvanShapeshifterOracle)
	if !ok || spec.Name != "Vesuvan Shapeshifter" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

func vesuvanName(t *testing.T, g *game.Game, id uuid.UUID) string {
	t.Helper()
	return effectstest.LayeredCard(t, g, id).Effective().Name
}

// vesuvanFaceDown casts the Shapeshifter face down for {3} and resolves it,
// beside a Grizzly Bears of its controller's and an Ogre of an opponent's.
func vesuvanFaceDown(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	bears := effectstest.SeedCopyableCreature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	ogre := effectstest.SeedCopyableCreature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	vs := effectstest.RfdHandCard(me, "Vesuvan Shapeshifter", "Creature — Shapeshifter", "{3}{U}{U}", vesuvanShapeshifterOracle, 0, 0)
	// A printed 0/0 (CR 704.5f applies to it), as an imported card's is.
	me.Hand.Cards[len(me.Hand.Cards)-1].PrintedPTKnown = true
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, vs, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, vs)
	if !ok || !c.FaceDown {
		t.Fatal("the face-down Shapeshifter is not on the battlefield (entering face down, it copies nothing)")
	}
	return g, me, vs, bears, ogre
}

// As it is turned face up for {1}{U}, it becomes a copy of the creature
// named, an opponent's included (not targeted), before any "turned face
// up" trigger looks.
func TestVesuvanShapeshifterCopiesAsItIsTurnedFaceUp(t *testing.T) {
	g, me, vs, _, ogre := vesuvanFaceDown(t)
	effectstest.FloatMana(t, g, me, "{C}{U}")
	if err := g.PerformSpecialAction(me.ID, vs, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, CopyID: ogre}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if got := vesuvanName(t, g, vs); got != "Ogre" {
		t.Fatalf("the Shapeshifter is %q, want a copy of Ogre", got)
	}
	c := effectstest.LayeredCard(t, g, vs)
	if e := c.Effective(); e.Power != 4 || e.Toughness != 4 {
		t.Fatalf("P/T = %d/%d, want 4/4", e.Power, e.Toughness)
	}
}

// Choosing nothing leaves a 0/0 Shapeshifter, which dies.
func TestVesuvanShapeshifterChoosingNothingIsA00(t *testing.T) {
	g, me, vs, _, _ := vesuvanFaceDown(t)
	effectstest.FloatMana(t, g, me, "{C}{U}")
	if err := g.PerformSpecialAction(me.ID, vs, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if g.Battlefield.Contains(vs) {
		t.Fatal("a 0/0 Shapeshifter survived")
	}
}

// It may not copy itself or a noncreature.
func TestVesuvanShapeshifterRefusesItselfAndNoncreatures(t *testing.T) {
	g, me, vs, _, _ := vesuvanFaceDown(t)
	land := effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	effectstest.FloatMana(t, g, me, "{C}{U}")
	for name, id := range map[string]uuid.UUID{"itself": vs, "a land": land, "nothing there": uuid.New()} {
		if err := g.PerformSpecialAction(me.ID, vs, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, CopyID: id}); err == nil {
			t.Fatalf("%s: turned face up", name)
		}
	}
	if c, _ := effectstest.BattlefieldCard(g, vs); !c.FaceDown {
		t.Fatal("a refused action turned it up")
	}
}

// Cast normally it enters as a copy; at its controller's upkeep the granted
// ability turns it face down, which ends the copy, and its own morph {1}{U}
// turns it up again to copy something else.
func TestVesuvanShapeshifterEntersAsACopyThenTurnsFaceDownAndUpAgain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
	bears := effectstest.SeedCopyableCreature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	ogre := effectstest.SeedCopyableCreature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	vs := effectstest.CastCatalogSpell(t, g, "Vesuvan Shapeshifter", "Creature — Shapeshifter", vesuvanShapeshifterOracle, nil)
	effectstest.ResolveWithCopyChoice(t, g, bears)
	if got := vesuvanName(t, g, vs); got != "Grizzly Bears" {
		t.Fatalf("the Shapeshifter is %q, want a copy of Grizzly Bears", got)
	}
	effectstest.AdvanceToStepOf(t, g, 1, game.StepUpkeep)
	effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, vs)
	if !ok || !c.FaceDown {
		t.Fatal("the upkeep ability did not turn it face down")
	}
	if c.Name != "Vesuvan Shapeshifter" || c.OracleID != vesuvanShapeshifterOracle {
		t.Fatalf("the card under the face-down permanent is %q, want the Shapeshifter (the copy ended)", c.Name)
	}
	effectstest.AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
	effectstest.FloatMana(t, g, me, "{C}{U}")
	if err := g.PerformSpecialAction(me.ID, vs, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, CopyID: ogre}); err != nil {
		t.Fatalf("turn face up again: %v", err)
	}
	if got := vesuvanName(t, g, vs); got != "Ogre" {
		t.Fatalf("the Shapeshifter is %q, want a copy of Ogre", got)
	}
}

// Declining the upkeep ability keeps the copy.
func TestVesuvanShapeshifterDecliningTheUpkeepKeepsTheCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
	bears := effectstest.SeedCopyableCreature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	vs := effectstest.CastCatalogSpell(t, g, "Vesuvan Shapeshifter", "Creature — Shapeshifter", vesuvanShapeshifterOracle, nil)
	effectstest.ResolveWithCopyChoice(t, g, bears)
	effectstest.AdvanceToStepOf(t, g, 1, game.StepUpkeep)
	effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, vs); c.FaceDown {
		t.Fatal("a declined upkeep ability turned it face down")
	}
	if got := vesuvanName(t, g, vs); got != "Grizzly Bears" {
		t.Fatalf("the Shapeshifter is %q, want still Grizzly Bears", got)
	}
}

// An effect that turns it face up names nothing, so its controller is
// asked; the copy is made before the turned-face-up event goes out.
func TestVesuvanShapeshifterTurnedUpByAnEffectAsks(t *testing.T) {
	g, me, vs, bears, _ := vesuvanFaceDown(t)
	var turned bool
	g.WithWriteLock(func() { turned = g.TurnFaceUpForEffect(uuid.Nil, me.ID, vs) })
	if !turned {
		t.Fatal("the effect did not turn it up")
	}
	effectstest.DcAnswerChooseCards(t, g, bears)
	if got := vesuvanName(t, g, vs); got != "Grizzly Bears" {
		t.Fatalf("the Shapeshifter is %q, want a copy of Grizzly Bears", got)
	}
}
