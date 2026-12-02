package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam5_d_temple_of_atropos_test.go — Temple of Atropos (Doctor Who,
// #5473, S82 GAP5 seams group D).

var seam5TempleOfAtropos = effectstest.PlaneFixture{Oracle: "9c925057-ac3d-461e-b505-f80e2fd38c8c", Name: "Temple of Atropos", TypeLine: "Plane — Time"}

func TestSeam5TempleOfAtroposIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, seam5TempleOfAtropos)
}

func TestSeam5TempleOfAtroposAddsABeginningPhaseAfterYourPostcombatMain(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5TempleOfAtropos)
	me := g.Seats[g.Turn.ActiveSeat]
	tapped := effectstest.PushVanillaCreature(g, me.ID, "Tapped Thing", 1, 1)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(tapped) })
	seq := g.Turn.Seq
	hand := me.Hand.Size()

	next := effectstest.StepOnce(t, g)
	if next.Seq != seq || next.Step != game.StepUpkeep {
		t.Fatalf("after the postcombat main phase: %+v, want the added beginning phase's upkeep in the same turn", next)
	}
	if effectstest.IsTapped(g, tapped) {
		t.Error("the added untap step did not untap")
	}
	if next := effectstest.StepOnce(t, g); next.Step != game.StepDraw {
		t.Fatalf("after the added upkeep: %+v, want the draw step", next)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d: the added draw step draws", me.Hand.Size(), hand+1)
	}
	if next := effectstest.StepOnce(t, g); next.Step != game.StepEnd || next.Seq != seq {
		t.Errorf("after the added beginning phase: %+v, want this turn's end step", next)
	}
}

func TestSeam5TempleOfAtroposChaosReversesTheTurnOrderThenPlaneswalks(t *testing.T) {
	g, up := effectstest.NewPlaneGame(t, seam5TempleOfAtropos)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.TurnOrderReversedForEffect() {
		t.Fatal("a blank roll reversed the turn order")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.TurnOrderReversedForEffect() {
		t.Fatal("chaos did not reverse the turn order")
	}
	if _, ok := effectstest.FaceUpPlane(g, seam5TempleOfAtropos.Oracle); ok {
		t.Error("Temple of Atropos is still face up: the chaos ability planeswalks")
	}
	if faceUp := g.PlanarFaceUpCards(); len(faceUp) != 1 || faceUp[0].InstanceID == up.InstanceID {
		t.Errorf("face-up planar cards %d after the planeswalk, want one new plane", len(faceUp))
	}
	seat := me.Seat
	effectstest.EndTurn(t, g)
	effectstest.AssertTurnOf(t, g, (seat+3)%4, false, "the turn after the reversal")
}
