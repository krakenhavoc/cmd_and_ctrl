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
