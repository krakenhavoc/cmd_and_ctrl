package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// Whose hand it was: a hand's cards are its owner's (CR 400.3).
func TestFromOwnHand(t *testing.T) {
	me, them := uuid.New(), uuid.New()
	for _, tc := range []struct {
		name          string
		player, owner uuid.UUID
		zone          ZoneKind
		want          bool
	}{
		{"my hand", me, me, ZoneHand, true},
		{"their hand", me, them, ZoneHand, false},
		{"my graveyard", me, me, ZoneGraveyard, false},
		{"no zone", me, me, "", false},
		{"unknown owner", me, uuid.Nil, ZoneHand, true},
		{"unknown player", uuid.Nil, them, ZoneHand, true},
	} {
		if got := FromOwnHand(tc.player, tc.owner, tc.zone); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// "Can't cast spells from anywhere other than their hands" (Avatar's Wrath)
// refuses a card in another player's hand.
func TestOutrightBanExceptTheirHandRefusesAnotherHand(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	banOpponentOutright(g, me, ZoneHand, g.UntilEndOfTurnDuration())
	if err := castGate(g, me, instantCard(me.ID), ZoneHand); err != nil {
		t.Errorf("a cast from their own hand: %v", err)
	}
	var banErr *CantCastError
	if err := castGate(g, me, instantCard(opp.ID), ZoneHand); !errors.As(err, &banErr) {
		t.Errorf("a cast from another player's hand: got %v, want a *CantCastError", err)
	}
}

// "This mana can't be spent to cast spells from your hand" (Heartwood
// Crafter) pays for a spell in another player's hand.
func TestNotFromHandManaPaysForASpellInAnotherHand(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	ctx := ManaSpendContext{Purpose: SpendPurposeCast, CastFrom: ZoneHand, Payer: me, SpellOwner: me}
	if ctx.matchesRestriction(ManaRestrictNotFromHand) {
		t.Error("the mana paid for a spell cast from its controller's hand")
	}
	ctx.SpellOwner = opp
	if !ctx.matchesRestriction(ManaRestrictNotFromHand) {
		t.Error("the mana did not pay for a spell cast from another player's hand")
	}
}
