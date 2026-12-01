package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// ownership_exchange_test.go — exchanging ownership of two cards (Timmerian
// Fiends, ADR 0229).
//
//	407.3  … These are the only cards that can add or remove cards from the
//	       ante zone or change a card's owner.
//	701.12a … if the entire exchange can't be completed, no part of the
//	       exchange occurs.
//	400.3  If an object would go to any library, graveyard, or hand other
//	       than its owner's, it goes to its owner's corresponding zone.

func exchangeTable(t *testing.T) (*Game, *Player, *Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	artifact := pushGateCard(g, "Their Relic", "Artifact", "", opp.ID)
	fiends := NewCard("Fiends", me.ID)
	fiends.TypeLine = "Creature — Horror"
	putInGraveyard(t, g, me, fiends)
	return g, me, opp, artifact, fiends.InstanceID
}

func exchange(g *Game, actor, a, b uuid.UUID) (ok bool, err error) {
	g.WithWriteLock(func() { ok, err = g.ExchangeOwnershipAndPutIntoGraveyardsForEffect(actor, a, b) })
	return ok, err
}

// The two cards swap owners; the artifact goes to its new owner's graveyard
// and the other card to its new owner's.
func TestOwnershipExchangeSwapsOwnersAndGraveyards(t *testing.T) {
	g, me, opp, artifact, fiends := exchangeTable(t)
	ok, err := exchange(g, me.ID, artifact, fiends)
	if err != nil || !ok {
		t.Fatalf("exchange: %v %v", ok, err)
	}
	if !me.Graveyard.Contains(artifact) || g.Battlefield.Contains(artifact) {
		t.Fatal("the artifact is not in my graveyard")
	}
	if !opp.Graveyard.Contains(fiends) || me.Graveyard.Contains(fiends) {
		t.Fatal("the other card is not in its new owner's graveyard")
	}
	for _, c := range me.Graveyard.Cards {
		if c.InstanceID == artifact && c.Owner != me.ID {
			t.Errorf("the artifact's owner is %v, want me", c.Owner)
		}
	}
	for _, c := range opp.Graveyard.Cards {
		if c.InstanceID == fiends && c.Owner != opp.ID {
			t.Errorf("the other card's owner is %v, want the opponent", c.Owner)
		}
	}
	// Plain card data: a snapshot carries the new owners.
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	for _, c := range restored.Seats[1].Graveyard.Cards {
		if c.InstanceID == fiends && c.Owner != opp.ID {
			t.Error("the restore lost the new owner")
		}
	}
}

// CR 701.12a: with one card out of the game the exchange does not happen;
// the artifact still goes to its own owner's graveyard.
func TestOwnershipExchangeNeedsBothCards(t *testing.T) {
	g, me, opp, artifact, _ := exchangeTable(t)
	ok, err := exchange(g, me.ID, artifact, uuid.New())
	if err != nil || ok {
		t.Fatalf("exchange with a missing card: %v %v", ok, err)
	}
	if !opp.Graveyard.Contains(artifact) {
		t.Error("the artifact did not go to its owner's graveyard")
	}
}

// An artifact no longer on the battlefield moves nothing.
func TestOwnershipExchangeWithTheArtifactGoneDoesNothing(t *testing.T) {
	g, me, _, artifact, fiends := exchangeTable(t)
	g.WithWriteLock(func() { _, _ = g.Battlefield.Remove(artifact) })
	ok, _ := exchange(g, me.ID, artifact, fiends)
	if ok || !me.Graveyard.Contains(fiends) {
		t.Error("something moved with the artifact gone")
	}
}

// Two cards with one owner exchange nothing; the artifact still goes to the
// graveyard.
func TestOwnershipExchangeOfOneOwnersCards(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	artifact := pushGateCard(g, "My Relic", "Artifact", "", me.ID)
	fiends := NewCard("Fiends", me.ID)
	putInGraveyard(t, g, me, fiends)
	ok, err := exchange(g, me.ID, artifact, fiends.InstanceID)
	if err != nil || !ok {
		t.Fatalf("exchange: %v %v", ok, err)
	}
	if !me.Graveyard.Contains(artifact) || !me.Graveyard.Contains(fiends.InstanceID) {
		t.Error("the cards are not both in my graveyard")
	}
}

// --- ADR 0229's 2026-11-30 amendment: a card in a hand (Tempest Efreet) ---

func handExchangeTable(t *testing.T) (*Game, *Player, *Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	theirs := NewCard("Their Card", opp.ID)
	theirs.TypeLine = "Sorcery"
	opp.Hand.PushTop(theirs)
	efreet := NewCard("Efreet", me.ID)
	efreet.TypeLine = "Creature — Efreet"
	putInGraveyard(t, g, me, efreet)
	return g, me, opp, theirs.InstanceID, efreet.InstanceID
}

func handExchange(g *Game, actor, revealed, other uuid.UUID) (ok bool, err error) {
	g.WithWriteLock(func() {
		ok, err = g.ExchangeOwnershipAndPutForEffect(actor,
			OwnershipExchangeLeg{Card: revealed, From: ZoneHand, To: ZoneHand},
			OwnershipExchangeLeg{Card: other, To: ZoneGraveyard})
	})
	return ok, err
}

func ownerOf(z *Zone, id uuid.UUID) uuid.UUID {
	for _, c := range z.Cards {
		if c.InstanceID == id {
			return c.Owner
		}
	}
	return uuid.Nil
}

// CR 407.3 / CR 400.3: the card in a hand swaps owners with the other card,
// goes to its new owner's hand, and the other card to its new owner's
// graveyard.
func TestOwnershipExchangeOfAHandCardPutsItIntoItsNewOwnersHand(t *testing.T) {
	g, me, opp, card, efreet := handExchangeTable(t)
	ok, err := handExchange(g, me.ID, card, efreet)
	if err != nil || !ok {
		t.Fatalf("exchange: %v %v", ok, err)
	}
	if !me.Hand.Contains(card) || opp.Hand.Contains(card) || ownerOf(me.Hand, card) != me.ID {
		t.Error("the hand card is not mine and in my hand")
	}
	if !opp.Graveyard.Contains(efreet) || me.Graveyard.Contains(efreet) || ownerOf(opp.Graveyard, efreet) != opp.ID {
		t.Error("the other card is not theirs and in their graveyard")
	}
}

// CR 701.12a: with the other card gone the exchange does not happen, and the
// hand card, already in its owner's hand, stays there.
func TestOwnershipExchangeOfAHandCardNeedsTheOtherCard(t *testing.T) {
	g, me, opp, card, _ := handExchangeTable(t)
	ok, err := handExchange(g, me.ID, card, uuid.New())
	if err != nil || ok {
		t.Fatalf("exchange with a missing card: %v %v", ok, err)
	}
	if !opp.Hand.Contains(card) || ownerOf(opp.Hand, card) != opp.ID {
		t.Error("the hand card moved or changed owner")
	}
}

// A first card that is no longer in a hand moves nothing.
func TestOwnershipExchangeOfACardThatLeftTheHandDoesNothing(t *testing.T) {
	g, me, opp, card, efreet := handExchangeTable(t)
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneHand, Owner: opp.ID}, ZoneRef{Kind: ZoneGraveyard, Owner: opp.ID}, card); err != nil {
		t.Fatal(err)
	}
	ok, err := handExchange(g, me.ID, card, efreet)
	if err != nil || ok {
		t.Fatalf("exchange: %v %v", ok, err)
	}
	if ownerOf(opp.Graveyard, card) != opp.ID || ownerOf(me.Graveyard, efreet) != me.ID {
		t.Error("something changed owner")
	}
}
