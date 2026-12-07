package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// cast_ban_this_card_test.go — S8-21: "you can't cast it again this
// turn" (Identify the Culprit), a granted ban on one card by its instance
// ID (CastBanThisCard).

func banThisCard(g *Game, p *Player, card Card) {
	g.WithWriteLock(func() {
		g.GrantCastBanForEffect(p.ID, CastBanRule{Kind: CastBanThisCard, Card: card.InstanceID.String()},
			"Test — you can't cast it again this turn", uuid.Nil, g.UntilEndOfTurnDuration())
	})
}

// TestThisCardBanRefusesOnlyThatCard: the banned card is refused from any
// zone; another card with the same name is not.
func TestThisCardBanRefusesOnlyThatCard(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me := g.Seats[0]
	banned := instantCard(me.ID)
	other := instantCard(me.ID)
	banThisCard(g, me, banned)

	for _, zone := range []ZoneKind{ZoneHand, ZoneGraveyard} {
		var banErr *CantCastError
		if err := castGate(g, me, banned, zone); !errors.As(err, &banErr) {
			t.Errorf("cast of the banned card from %s: got %v, want a *CantCastError", zone, err)
		}
	}
	if err := castGate(g, me, other, ZoneHand); err != nil {
		t.Errorf("another card of the same name is refused: %v", err)
	}
	if err := castGate(g, g.Seats[1], banned, ZoneHand); err != nil {
		t.Errorf("the ban reaches another seat: %v", err)
	}
}

// TestAnEmptyThisCardBanRefusesNothing: a rule with no card bans nothing.
func TestAnEmptyThisCardBanRefusesNothing(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.GrantCastBanForEffect(me.ID, CastBanRule{Kind: CastBanThisCard}, "Test", uuid.Nil, g.UntilEndOfTurnDuration())
	})
	if err := castGate(g, me, instantCard(me.ID), ZoneHand); err != nil {
		t.Errorf("an empty this-card ban refused a cast: %v", err)
	}
}

// TestThisCardBanSurvivesASnapshot: the card rides the restore point.
func TestThisCardBanSurvivesASnapshot(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me := g.Seats[0]
	banned := instantCard(me.ID)
	banThisCard(g, me, banned)
	snap := g.CaptureSnapshot()
	restored, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if err := castGate(restored, restored.Seats[0], banned, ZoneHand); err == nil {
		t.Error("the ban did not survive a snapshot round-trip")
	}
}
