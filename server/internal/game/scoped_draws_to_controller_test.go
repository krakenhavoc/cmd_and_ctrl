package game

import (
	"testing"

	"github.com/google/uuid"
)

// scoped_draws_to_controller_test.go — #5612: Plagiarize's "until end of turn,
// if target player would draw a card, instead that player skips that draw and
// you draw a card" (scoped_draws_to_controller.go). The card is tested end to
// end in cards/effects.

func stackLibrary(p *Player, n int) {
	for i := 0; i < n; i++ {
		p.Library.PushTop(Card{InstanceID: uuid.New(), Name: "Lib", TypeLine: "Creature — Test", Owner: p.ID, Controller: p.ID})
	}
}

// Every draw the named player would make is skipped and the controller draws
// instead; the record is not spent, and a record naming no player is refused.
func TestDrawsGoToControllerSkipsEveryDrawOfTheNamedPlayer(t *testing.T) {
	g := newActiveGame(t)
	you, them := g.Seats[0], g.Seats[1]
	stackLibrary(you, 5)
	stackLibrary(them, 5)
	var ok, bad bool
	g.WithWriteLock(func() {
		ok = g.DrawsGoToControllerForEffect(uuid.New(), you.ID, them.ID, "test")
		bad = g.DrawsGoToControllerForEffect(uuid.New(), you.ID, uuid.Nil, "test")
	})
	if !ok || bad {
		t.Fatalf("record written = %v, record naming no player written = %v", ok, bad)
	}
	yours, theirs := you.Hand.Size(), them.Hand.Size()
	theirLibrary := them.Library.Size()
	var err error
	g.WithWriteLock(func() { err = g.DrawNForEffect(them.ID, 3) })
	if err != nil {
		t.Fatalf("draw three: %v", err)
	}
	if them.Hand.Size() != theirs || them.Library.Size() != theirLibrary {
		t.Errorf("the named player drew: hand %d → %d", theirs, them.Hand.Size())
	}
	if you.Hand.Size() != yours+3 {
		t.Errorf("the controller drew %d, want 3", you.Hand.Size()-yours)
	}
}

// A draw by anyone else is untouched.
func TestDrawsGoToControllerIgnoresOtherPlayersDraws(t *testing.T) {
	g := newActiveGame(t)
	you, them := g.Seats[0], g.Seats[1]
	stackLibrary(you, 2)
	g.WithWriteLock(func() { g.DrawsGoToControllerForEffect(uuid.New(), you.ID, them.ID, "test") })
	before := you.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(you.ID, 1) })
	if you.Hand.Size() != before+1 {
		t.Error("the controller's own draw was not an ordinary draw")
	}
}

// The record names the controller, so it survives a restore point.
func TestDrawsGoToControllerSurvivesARestore(t *testing.T) {
	g := newActiveGame(t)
	you, them := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { g.DrawsGoToControllerForEffect(uuid.New(), you.ID, them.ID, "test") })
	_, r := roundTrip(t, g)
	y, p := r.playerByIDLocked(you.ID), r.playerByIDLocked(them.ID)
	stackLibrary(y, 2)
	stackLibrary(p, 2)
	before, theirs := y.Hand.Size(), p.Hand.Size()
	r.WithWriteLock(func() { _ = r.DrawNForEffect(p.ID, 1) })
	if y.Hand.Size() != before+1 || p.Hand.Size() != theirs {
		t.Errorf("after a restore: controller hand %d → %d, drawer hand %d → %d", before, y.Hand.Size(), theirs, p.Hand.Size())
	}
}
