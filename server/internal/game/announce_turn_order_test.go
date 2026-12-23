package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// #7468, CR 101.4b and 603.3b: with a trigger to announce for two
// players, the later one in turn order is asked once the earlier one has
// chosen, whichever source came first on the battlefield.
func TestALaterPlayersTargetPromptWaitsForTheEarlierPlayers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		apFirst bool
	}{
		{"the active player's source first", true},
		{"the other player's source first", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withBatchCatalog(t)
			g := newFourPlayerActiveGame(t)
			ap, nap := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
			var apSrc, napSrc uuid.UUID
			if tc.apFirst {
				apSrc = pushBatchSource(g, ap, batchTargetedOracle)
				napSrc = pushBatchSource(g, nap, batchModalOracle)
			} else {
				napSrc = pushBatchSource(g, nap, batchModalOracle)
				apSrc = pushBatchSource(g, ap, batchTargetedOracle)
			}
			fireBatch(g, third)

			mine, theirs := openPickTarget(g, ap.ID), openModePick(t, g, nap.ID)
			if mine == nil || theirs == nil {
				t.Fatal("both announcements should be queued")
			}
			if w := g.ChoiceWaitsFor(mine); w != uuid.Nil {
				t.Errorf("the active player waits for %s", w)
			}
			if w := g.ChoiceWaitsFor(theirs); w != ap.ID {
				t.Errorf("the next player waits for %s, want the active player", w)
			}
			if err := g.ResolveModePick(theirs.ID, nap.ID, []int{1}); !errors.Is(err, ErrEarlierPlayerChoosing) {
				t.Fatalf("an answer before the active player's: %v, want ErrEarlierPlayerChoosing", err)
			}
			// The wait is read off the queue, so a copy of the game has it.
			c := g.Clone()
			if w := c.ChoiceWaitsFor(openModePick(t, c, nap.ID)); w != ap.ID {
				t.Errorf("in a copy the next player waits for %s, want the active player", w)
			}
			if err := g.ResolvePickTarget(mine.ID, ap.ID, TargetRef{Kind: TargetPlayer, ID: nap.ID}); err != nil {
				t.Fatalf("the active player's answer: %v", err)
			}
			if w := g.ChoiceWaitsFor(theirs); w != uuid.Nil {
				t.Errorf("still waiting for %s", w)
			}
			if err := g.ResolveModePick(theirs.ID, nap.ID, []int{1}); err != nil {
				t.Fatalf("the next player's answer: %v", err)
			}
			a, n := stackItemFrom(g, apSrc), stackItemFrom(g, napSrc)
			if a == nil || n == nil || n.Seq < a.Seq {
				t.Errorf("placement: active player's %+v, next player's %+v, want both, the next player's on top", a, n)
			}
		})
	}
}

// One player's own prompts never wait for each other, and an earlier
// player who leaves stops holding the later one (CR 800.4a).
func TestAnnouncementWaitEndsWhenTheEarlierPlayerLeaves(t *testing.T) {
	withBatchCatalog(t)
	g := newFourPlayerActiveGame(t)
	first, second := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)], g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	pushBatchSource(g, second, batchTargetedOracle)
	pushBatchSource(g, second, batchModalOracle)
	pushBatchSource(g, first, batchTargetedOracle)
	fireBatch(g, g.Seats[g.Turn.ActiveSeat])

	target, mode := openPickTarget(g, second.ID), openModePick(t, g, second.ID)
	for _, c := range []*PendingChoice{target, mode} {
		if w := g.ChoiceWaitsFor(c); w != first.ID {
			t.Fatalf("%s waits for %s, want the player before", c.Kind, w)
		}
	}
	if err := g.Concede(first.ID); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*PendingChoice{target, mode} {
		if w := g.ChoiceWaitsFor(c); w != uuid.Nil {
			t.Errorf("%s still waits for %s", c.Kind, w)
		}
	}
}

// An earlier player who gets another announcement while the later one is
// choosing is waited for again (CR 101.4d).
func TestAnnouncementWaitReturnsWhenTheEarlierPlayerIsAskedAgain(t *testing.T) {
	withBatchCatalog(t)
	g := newFourPlayerActiveGame(t)
	ap, nap := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushBatchSource(g, nap, batchTargetedOracle)
	pushBatchSource(g, ap, batchTargetedOracle)
	fireBatch(g, ap)
	mine, theirs := openPickTarget(g, ap.ID), openPickTarget(g, nap.ID)
	if err := g.ResolvePickTarget(mine.ID, ap.ID, TargetRef{Kind: TargetPlayer, ID: nap.ID}); err != nil {
		t.Fatal(err)
	}
	if w := g.ChoiceWaitsFor(theirs); w != uuid.Nil {
		t.Fatalf("still waiting for %s", w)
	}

	fireBatch(g, ap)
	if openPickTarget(g, ap.ID) == nil {
		t.Fatal("the active player's trigger did not ask again")
	}
	if w := g.ChoiceWaitsFor(theirs); w != ap.ID {
		t.Errorf("the next player waits for %s, want the active player", w)
	}
}
