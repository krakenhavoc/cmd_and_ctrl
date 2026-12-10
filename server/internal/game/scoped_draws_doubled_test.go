package game

import (
	"testing"

	"github.com/google/uuid"
)

// scoped_draws_doubled_test.go — S10-18: "until end of turn, if you would draw
// a card, draw two cards instead" as a ScopedEffect record
// (scoped_draws_doubled.go). The card is tested end to end in cards/effects.

// Each card the named player would draw is two, every time this turn, and a
// record naming no player is refused.
func TestDrawsDoubledDoublesEveryDrawOfTheNamedPlayer(t *testing.T) {
	g := newActiveGame(t)
	you := g.Seats[0]
	stackLibrary(you, 20)
	var ok, bad bool
	g.WithWriteLock(func() {
		ok = g.DrawsDoubledUntilEndOfTurnForEffect(uuid.New(), you.ID, you.ID, "test")
		bad = g.DrawsDoubledUntilEndOfTurnForEffect(uuid.New(), you.ID, uuid.Nil, "test")
	})
	if !ok || bad {
		t.Fatalf("record written = %v, record naming no player written = %v", ok, bad)
	}
	before := you.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(you.ID, 1) })
	if got := you.Hand.Size() - before; got != 2 {
		t.Fatalf("draw one drew %d, want 2", got)
	}
	before = you.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(you.ID, 3) })
	if got := you.Hand.Size() - before; got != 6 {
		t.Errorf("draw three drew %d, want 6 (each draw doubled, the record not spent)", got)
	}
}

// Another player's draw is untouched, and two records are four cards.
func TestDrawsDoubledIsPerPlayerAndStacks(t *testing.T) {
	g := newActiveGame(t)
	you, them := g.Seats[0], g.Seats[1]
	stackLibrary(you, 10)
	stackLibrary(them, 10)
	g.WithWriteLock(func() {
		g.DrawsDoubledUntilEndOfTurnForEffect(uuid.New(), you.ID, you.ID, "first")
		g.DrawsDoubledUntilEndOfTurnForEffect(uuid.New(), you.ID, you.ID, "second")
	})
	theirs := them.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(them.ID, 1) })
	if them.Hand.Size() != theirs+1 {
		t.Errorf("another player drew %d, want 1", them.Hand.Size()-theirs)
	}
	before := you.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(you.ID, 1) })
	if got := you.Hand.Size() - before; got != 4 {
		t.Errorf("a draw under two records drew %d, want 4", got)
	}
}

// The record survives a restore point.
func TestDrawsDoubledSurvivesARestore(t *testing.T) {
	g := newActiveGame(t)
	you := g.Seats[0]
	g.WithWriteLock(func() { g.DrawsDoubledUntilEndOfTurnForEffect(uuid.New(), you.ID, you.ID, "test") })
	_, r := roundTrip(t, g)
	y := r.playerByIDLocked(you.ID)
	stackLibrary(y, 10)
	before := y.Hand.Size()
	r.WithWriteLock(func() { _ = r.DrawNForEffect(y.ID, 1) })
	if got := y.Hand.Size() - before; got != 2 {
		t.Fatalf("after a restore a draw drew %d, want 2", got)
	}
}

// The record ends with the turn (CR 514.2).
func TestDrawsDoubledEndsAtCleanup(t *testing.T) {
	g := newActiveGame(t)
	you := g.Seats[0]
	stackLibrary(you, 10)
	g.WithWriteLock(func() { g.DrawsDoubledUntilEndOfTurnForEffect(uuid.New(), you.ID, you.ID, "test") })
	advanceIntoCleanup(t, g)
	before := you.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(you.ID, 1) })
	if got := you.Hand.Size() - before; got != 1 {
		t.Errorf("after cleanup a draw drew %d, want 1", got)
	}
}
