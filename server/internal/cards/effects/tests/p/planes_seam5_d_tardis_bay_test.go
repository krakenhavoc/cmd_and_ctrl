package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam5_d_tardis_bay_test.go — TARDIS Bay (Doctor Who, #5473, S82
// GAP5 seams group D).

var seam5TardisBay = effectstest.PlaneFixture{Oracle: "424b2702-e7c6-4056-8466-a43782d7df2b", Name: "TARDIS Bay", TypeLine: "Plane — Gallifrey"}

func TestSeam5TardisBayIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, seam5TardisBay)
}

func TestSeam5TardisBayCascadesTheFirstSpellOfManaValueTwoOrMore(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5TardisBay)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedCheapLibrary(g, me, 8)

	// A one-drop does not use the turn's cascade up.
	effectstest.CastWithCost(t, g, "One Drop", "Sorcery", "{G}", "")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountMayCastPrompts(g); got != 0 {
		t.Fatalf("a mana value 1 spell got %d cascade offers, want 0", got)
	}
	effectstest.CastWithCost(t, g, "Three Drop", "Sorcery", "{2}{G}", "")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountMayCastPrompts(g); got != 1 {
		t.Fatalf("the first mana value 2+ spell got %d cascade offers, want 1", got)
	}
	effectstest.AnswerAllMayCast(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastWithCost(t, g, "Second Three Drop", "Sorcery", "{2}{G}", "")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountMayCastPrompts(g); got != 0 {
		t.Errorf("the second mana value 2+ spell got %d cascade offers, want 0", got)
	}

	// The next player's turn: they are the planar controller now, and
	// their first such spell cascades.
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.SeedCheapLibrary(g, next, 8)
	effectstest.CastWithCost(t, g, "Their Two Drop", "Sorcery", "{1}{R}", "")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountMayCastPrompts(g); got != 1 {
		t.Errorf("the new planar controller's first mana value 2+ spell got %d cascade offers, want 1", got)
	}
}

func TestSeam5TardisBayDoesNotCascadeAnOpponentsSpellOnYourTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5TardisBay)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.SeedCheapLibrary(g, opp, 8)
	spell := effectstest.PushHandCardWithManaCost(opp, "Their Instant", "Instant", "{2}{U}")
	opp.ManaPool.AddMana(game.ManaToken{Color: "U"}, game.ManaToken{Color: "C"}, game.ManaToken{Color: "C"})
	if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("an opponent's instant on your turn: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountMayCastPrompts(g); got != 0 {
		t.Errorf("an opponent's spell got %d cascade offers, want 0", got)
	}
}

func TestSeam5TardisBayChaosStealsAnArtifactThenPlaneswalks(t *testing.T) {
	g, up := effectstest.NewPlaneGame(t, seam5TardisBay)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	relic := effectstest.PushArtifactForTest(g, opp.ID, "Their Relic")
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ControllerOf(t, g, relic) != opp.ID {
		t.Fatal("a blank roll took the artifact")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, relic)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ControllerOf(t, g, relic); got != me.ID {
		t.Errorf("the artifact is controlled by %v, want the planar controller", got)
	}
	if _, ok := effectstest.FaceUpPlane(g, seam5TardisBay.Oracle); ok {
		t.Error("TARDIS Bay is still face up: the chaos ability planeswalks")
	}
	if faceUp := g.PlanarFaceUpCards(); len(faceUp) != 1 || faceUp[0].InstanceID == up.InstanceID {
		t.Error("no new plane face up after the planeswalk")
	}
	// The theft is for good: it outlives the turn.
	effectstest.ToNextUpkeep(t, g)
	if got := effectstest.ControllerOf(t, g, relic); got != me.ID {
		t.Errorf("the artifact went back at the end of the turn: controlled by %v", got)
	}
}
