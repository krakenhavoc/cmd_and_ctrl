package game

import (
	"encoding/json"
	"testing"
)

// duration_additional_end_step_test.go — "until your next end step" and
// "until the next end step" in a turn with more than one (CR 500.9,
// Y'shtola Rhul). An effect lasts as long as its text says (CR 611.2a),
// and the next end step after one made in the first is the added one.

// inTheAddedEndStep walks seat 0 to its end step, has make create the
// duration there, and moves on to an end step added after it. It returns
// whether the duration was over before the step and in it.
func inTheAddedEndStep(t *testing.T, make func(g *Game) Duration) (g *Game, card func() bool, before bool) {
	t.Helper()
	g = newFourPlayerActiveGame(t)
	advanceToStepOfSeat(t, g, 0, StepEnd)
	me := g.Seats[0]
	var d Duration
	g.WithWriteLock(func() {
		d = make(g)
		g.AddStepAfterCurrentForEffect(me.ID, StepEnd)
	})
	id := exiledWithGrant(t, g, me, "Impulsed Card", CastPermission{Player: me.ID, Duration: d})
	card = func() bool { return castableFromExileBy(g, id, me.ID) }
	before = card()
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	if g.Turn.Step != StepEnd || g.Turn.StepOrdinal != 2 {
		t.Fatalf("at %+v, want the additional end step", g.Turn)
	}
	return g, card, before
}

func TestUntilYourNextEndStepEndsAtAnAdditionalEndStep(t *testing.T) {
	g, live, before := inTheAddedEndStep(t, func(g *Game) Duration {
		return g.UntilYourNextEndStepDuration(g.Seats[0].ID)
	})
	if !before {
		t.Fatal("over in the end step it was made in")
	}
	if live() {
		t.Error("still running in the additional end step")
	}
	// Not back again later.
	advanceToStepOfSeat(t, g, 1, StepPrecombatMain)
	if live() {
		t.Error("the ended window came back in the next turn")
	}
}

func TestUntilTheNextEndStepEndsAtAnAdditionalEndStep(t *testing.T) {
	g, live, before := inTheAddedEndStep(t, func(g *Game) Duration { return g.UntilNextEndStepDuration() })
	if !before {
		t.Fatal("over in the end step it was made in")
	}
	if live() {
		t.Error("still running in the additional end step")
	}
	advanceToStepOfSeat(t, g, 1, StepPrecombatMain)
	if live() {
		t.Error("the ended window came back in the next turn")
	}
}

// Another player's additional end step is not yours.
func TestAnOpponentsAdditionalEndStepDoesNotEndYours(t *testing.T) {
	_, live, _ := inTheAddedEndStep(t, func(g *Game) Duration {
		return g.UntilYourNextEndStepDuration(g.Seats[1].ID)
	})
	if !live() {
		t.Error("seat 0's additional end step ended seat 1's window")
	}
}

// One made in the additional end step waits for the next turn's.
func TestUntilYourNextEndStepMadeInAnAdditionalEndStep(t *testing.T) {
	g, _, _ := inTheAddedEndStep(t, func(g *Game) Duration { return g.UntilYourNextEndStepDuration(g.Seats[0].ID) })
	me := g.Seats[0]
	id, _ := grantUntilNextEndStep(t, g, 0)
	advanceToStepOfSeat(t, g, 1, StepEnd)
	if !castableFromExileBy(g, id, me.ID) {
		t.Error("over before my next end step")
	}
	advanceToStepOfSeat(t, g, 0, StepEnd)
	if castableFromExileBy(g, id, me.ID) {
		t.Error("the window outlived my next end step")
	}
}

// A window made in the first end step comes back from a restore point and
// still ends at the added one.
func TestRestoreBetweenTheTwoEndSteps(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	advanceToStepOfSeat(t, g, 0, StepEnd)
	me := g.Seats[0]
	var yours, next Duration
	g.WithWriteLock(func() {
		yours, next = g.UntilYourNextEndStepDuration(me.ID), g.UntilNextEndStepDuration()
		g.AddStepAfterCurrentForEffect(me.ID, StepEnd)
	})
	a := exiledWithGrant(t, g, me, "Yours", CastPermission{Player: me.ID, Duration: yours})
	b := exiledWithGrant(t, g, me, "Next", CastPermission{Player: me.ID, Duration: next})
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if !castableFromExileBy(r, a, me.ID) || !castableFromExileBy(r, b, me.ID) {
		t.Fatal("a window was over in the end step it was made in")
	}
	if _, err := r.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	if castableFromExileBy(r, a, me.ID) || castableFromExileBy(r, b, me.ID) {
		t.Error("a window outlived the additional end step")
	}
}
