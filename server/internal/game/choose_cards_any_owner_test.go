package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// choose_cards_any_owner_test.go pins #5458's any-owner pick
// (ChooseCardsPrompt.AnyOwner): Dermotaxi's "exile a creature card from a
// graveyard" (CR 614.12, 406.6) names a card in ANY player's graveyard, so
// the live-zone re-check accepts every player's graveyard, still refuses a
// card that left the graveyards, and survives a snapshot round-trip.

// anyOwnerGraveyardCard puts a creature card in p's graveyard.
func anyOwnerGraveyardCard(g *Game, p *Player, name string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(Card{InstanceID: id, Name: name, TypeLine: "Creature — Test", Owner: p.ID, Controller: p.ID})
	})
	return id
}

// anyOwnerPick queues a keyed one-card pick over `cards` for `chooser`,
// re-checked against the graveyard zone, AnyOwner as given.
func anyOwnerPick(g *Game, chooser uuid.UUID, cards []uuid.UUID, anyOwner bool) uuid.UUID {
	var id uuid.UUID
	g.WithWriteLock(func() {
		id = g.QueueChooseCardsForEffect(ChooseCardsPrompt{
			Chooser:  chooser,
			Question: "exile a creature card from a graveyard",
			Cards:    cards,
			Min:      1,
			Max:      1,
			ThenKey:  chooseCardsNothing,
			LiveZone: ZoneGraveyard,
			AnyOwner: anyOwner,
		})
	})
	return id
}

// TestAnAnyOwnerPickAcceptsACardInAnotherPlayersGraveyard — CR 614.12 /
// 406.6: the opponent's graveyard is "a graveyard"; without AnyOwner the
// same pick is held to the chooser's own graveyard, as before.
func TestAnAnyOwnerPickAcceptsACardInAnotherPlayersGraveyard(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	theirs := anyOwnerGraveyardCard(g, opp, "Theirs")

	narrow := anyOwnerPick(g, me.ID, []uuid.UUID{theirs}, false)
	if err := g.ResolveChooseCards(narrow, me.ID, []uuid.UUID{theirs}); err == nil {
		t.Fatal("a pick held to the chooser's graveyard accepted the opponent's card")
	}
	g.WithWriteLock(func() {
		if idx, _ := g.findChoiceLocked(narrow); idx >= 0 {
			g.dropChoiceLocked(idx)
		}
	})

	wide := anyOwnerPick(g, me.ID, []uuid.UUID{theirs}, true)
	if err := g.ResolveChooseCards(wide, me.ID, []uuid.UUID{theirs}); err != nil {
		t.Fatalf("an any-owner pick refused the opponent's graveyard card: %v", err)
	}
}

// TestAnAnyOwnerPickRefusesACardThatLeftTheGraveyards — the widening is of
// owners, not of zones: a card now in a hand is not in a graveyard, and once
// every candidate has gone the prompt is withdrawn (#1045's prune).
func TestAnAnyOwnerPickRefusesACardThatLeftTheGraveyards(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	theirs := anyOwnerGraveyardCard(g, opp, "Theirs")
	pick := anyOwnerPick(g, me.ID, []uuid.UUID{theirs}, true)
	g.WithWriteLock(func() {
		c, err := opp.Graveyard.Remove(theirs)
		if err != nil {
			t.Fatalf("remove: %v", err)
		}
		opp.Hand.PushTop(c)
	})
	if err := g.ResolveChooseCards(pick, me.ID, []uuid.UUID{theirs}); err == nil {
		t.Fatal("named a card that is in a hand")
	}
	g.WithWriteLock(func() { g.pruneCardSetChoicesLocked() })
	g.WithWriteLock(func() {
		if idx, _ := g.findChoiceLocked(pick); idx >= 0 {
			t.Error("a pick with no candidate left in any graveyard was not withdrawn")
		}
	})
}

// TestAnAnyOwnerPickSurvivesASnapshotRoundTrip — the widening is plain data
// on the pending choice (chooseAnyOwner), additive within the version.
func TestAnAnyOwnerPickSurvivesASnapshotRoundTrip(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	theirs := anyOwnerGraveyardCard(g, opp, "Theirs")
	pick := anyOwnerPick(g, me.ID, []uuid.UUID{theirs}, true)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var back GameSnapshot
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	restored, err := back.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	var carried bool
	restored.WithWriteLock(func() {
		if idx, c := restored.findChoiceLocked(pick); idx >= 0 {
			carried = c.ChooseAnyOwner
		}
	})
	if !carried {
		t.Fatal("the restored pick lost ChooseAnyOwner")
	}
	if err := restored.ResolveChooseCards(pick, me.ID, []uuid.UUID{theirs}); err != nil {
		t.Fatalf("the restored pick refused the opponent's graveyard card: %v", err)
	}
}
