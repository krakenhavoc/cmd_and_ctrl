package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam5_d_two_streams_test.go — Two Streams Facility (Doctor Who,
// #5473, S82 GAP5 seams group D).

var seam5TwoStreams = effectstest.PlaneFixture{Oracle: "d8aa7f2d-2280-42d4-b082-1b5d45df77c5", Name: "Two Streams Facility", TypeLine: "Plane — Apalapucia"}

func TestSeam5TwoStreamsIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, seam5TwoStreams)
}

// seam5AnswerTwoStreams answers each player's question in turn order from
// the active player: index 0 is green anchor, 1 red waterfall.
func seam5AnswerTwoStreams(t *testing.T, g *game.Game, answers ...int) {
	t.Helper()
	for i, a := range answers {
		p := g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)]
		if c := effectstest.LatestOptionPickFor(g, p.ID); c == nil {
			t.Fatalf("seat %d (turn order %d) was not asked", p.Seat, i)
		}
		effectstest.AnswerOptionPick(t, g, p.ID, a)
	}
}

func seam5LandDrops(g *game.Game, p uuid.UUID) int {
	n := 0
	g.WithWriteLock(func() { n = g.LandDropsRemainingLocked(p) })
	return n
}

func TestSeam5TwoStreamsFirstUpkeepChoicesGiveLandsOrPowerAndHaste(t *testing.T) {
	g := effectstest.NewStartingPlaneGame(t, seam5TwoStreams)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a := g.Seats[(g.Turn.ActiveSeat+1)%4]
	b := g.Seats[(g.Turn.ActiveSeat+2)%4]
	seam5AnswerTwoStreams(t, g, 0, 1, 0, 1)
	effectstest.PassPriorityAroundTable(t, g)

	if got := seam5LandDrops(g, me.ID); got != 2 {
		t.Errorf("the green anchor player has %d land drops, want 2", got)
	}
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, a.ID, "Theirs", "Creature — Bear", 2, 2)
	if p, _ := effectstest.PtOf(t, g, mine); p != 2 {
		t.Errorf("a green anchor player's creature has power %d, want 2", p)
	}
	if effectstest.HasEffectiveKeyword(t, g, mine, "haste") {
		t.Error("a green anchor player's creature has haste")
	}
	if p, _ := effectstest.PtOf(t, g, theirs); p != 4 {
		t.Errorf("a red waterfall player's creature has power %d, want 4", p)
	}
	if !effectstest.HasEffectiveKeyword(t, g, theirs, "haste") {
		t.Error("a red waterfall player's creature has no haste")
	}
	// A creature that changes hands follows its new controller's choice.
	g.WithWriteLock(func() {
		if !g.GainControlForEffect(uuid.Nil, theirs, b.ID, game.IndefiniteDuration(), "test — control") {
			t.Fatal("GainControlForEffect refused")
		}
	})
	// The pass that moves control settles on the next read (the control
	// change it emits invalidates it once more).
	g.RunStateChecksForTest()
	_, _ = effectstest.PtOf(t, g, theirs)
	if p, _ := effectstest.PtOf(t, g, theirs); p != 2 {
		t.Errorf("a creature now controlled by a green anchor player has power %d, want 2", p)
	}

	// The next upkeep is not the first of the game: nobody is asked.
	effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if c := effectstest.LatestOptionPickFor(g, p.ID); c != nil {
			t.Fatalf("seat %d was asked again at a later upkeep", p.Seat)
		}
	}
}

func TestSeam5TwoStreamsPlaneswalkAsksAndChaosSwapsAndFaceDownForgets(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5TwoStreams)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a := g.Seats[(g.Turn.ActiveSeat+1)%4]
	// Face up as the starting plane would be, nobody has chosen: nothing.
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	if p, _ := effectstest.PtOf(t, g, mine); p != 2 || seam5LandDrops(g, me.ID) != 1 {
		t.Fatal("the plane does something before anyone has chosen")
	}
	planeswalkToPlane(t, g, seam5TwoStreams.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	seam5AnswerTwoStreams(t, g, 1, 0, 0, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, mine); p != 4 {
		t.Errorf("the red waterfall player's creature has power %d, want 4", p)
	}
	if got := seam5LandDrops(g, a.ID); got != 2 {
		t.Errorf("a green anchor player has %d land drops, want 2", got)
	}

	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, mine); p != 4 {
		t.Fatalf("a blank roll changed the choices: power %d", p)
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, mine); p != 2 {
		t.Errorf("after chaos the planar controller (now green anchor) has a creature with power %d, want 2", p)
	}
	if got := seam5LandDrops(g, me.ID); got != 2 {
		t.Errorf("after chaos the planar controller has %d land drops, want 2", got)
	}
	theirs := effectstest.B12Creature(g, a.ID, "Theirs", "Creature — Bear", 2, 2)
	if p, _ := effectstest.PtOf(t, g, theirs); p != 4 {
		t.Errorf("after chaos a former green anchor player's creature has power %d, want 4", p)
	}

	// Planeswalked away from, the plane forgets: nothing applies.
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, theirs); p != 2 {
		t.Errorf("with the plane face down a creature has power %d, want 2", p)
	}
	if got := seam5LandDrops(g, me.ID); got != 1 {
		t.Errorf("with the plane face down the planar controller has %d land drops, want 1", got)
	}
}
