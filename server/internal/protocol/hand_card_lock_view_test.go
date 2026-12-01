package protocol

import (
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hand_card_lock_view_test.go — S82 (#5458): ONE card a player plays with
// revealed in their hand and can't play (Firestorm Phoenix,
// game/hand_card_lock.go) reaches every seat's frame face up (CR
// 701.20a), the cards beside it stay hidden, the owner's copy says why
// it can't be cast, and the card is hidden again once it leaves the hand
// (CR 400.7).
func TestALockedHandCardIsRevealedToEverySeatAlone(t *testing.T) {
	g := buildThreeSeatGame(t)
	owner, other, bystander := g.Seats[1], g.Seats[0], g.Seats[2]
	inHand := func(name string) game.Card {
		c := game.NewCard(name, owner.ID)
		c.TypeLine = "Instant"
		c.AddKnower(owner.ID)
		return c
	}
	locked, hidden := inHand("Returned Phoenix"), inHand("Secret Plan")
	g.WithWriteLock(func() {
		owner.Hand.PushTop(locked)
		owner.Hand.PushTop(hidden)
	})
	for _, viewer := range []string{other.ID.String(), bystander.ID.String(), SpectatorViewerID} {
		if got := handNamesSeenBy(t, g, owner.ID, viewer); len(got) != 0 {
			t.Fatalf("before the lock, %s already sees %v", viewer, got)
		}
	}

	g.WithWriteLock(func() {
		if !g.LockHandCardForEffect(locked.InstanceID, locked.InstanceID, "Firestorm Phoenix") {
			t.Fatal("no record written")
		}
	})
	for _, viewer := range []string{other.ID.String(), bystander.ID.String(), SpectatorViewerID} {
		if got := handNamesSeenBy(t, g, owner.ID, viewer); !slices.Equal(got, []string{"Returned Phoenix"}) {
			t.Errorf("%s sees %v, want only the locked card", viewer, got)
		}
	}
	for _, s := range FilterViewFor(ViewOfGame(g), owner.ID.String()).Seats {
		if s.ID != owner.ID.String() {
			continue
		}
		for _, c := range s.Hand.Cards {
			switch c.Name {
			case "Returned Phoenix":
				if len(c.KnownBySeats) != 2 {
					t.Errorf("locked card: known_by_seats = %v, want the other two seats", c.KnownBySeats)
				}
				if !strings.Contains(c.CantCast, "can't be played") {
					t.Errorf("locked card: cant_cast = %q, want the lock's clause", c.CantCast)
				}
			case "Secret Plan":
				if len(c.KnownBySeats) != 0 {
					t.Errorf("free card: known_by_seats = %v, want none", c.KnownBySeats)
				}
			}
		}
	}

	// It leaves the hand and comes back: a new object, hidden again.
	g.WithWriteLock(func() {
		c, err := owner.Hand.Remove(locked.InstanceID)
		if err != nil {
			t.Fatalf("remove: %v", err)
		}
		c.ObjectEpoch++
		owner.Hand.PushTop(c)
	})
	if got := handNamesSeenBy(t, g, owner.ID, bystander.ID.String()); len(got) != 0 {
		t.Errorf("the new object is still revealed: %v", got)
	}
}
