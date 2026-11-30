package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// ignore_effect_exile_test.go — S82 (#5458), CR 116.2d: an ignore priced
// "exile three cards from their graveyard" (Lost in Thought), and the
// reader an Aura's restriction uses to switch off while it is ignored.

const lostOracle = "probe-lost-in-thought"

func lostTable(t *testing.T) (*Game, *Player, uuid.UUID) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{lostOracle: {}})
	prev := CatalogIgnorableEffect
	CatalogIgnorableEffect = func(key string) *IgnorableEffect {
		if key != lostOracle {
			return nil
		}
		return &IgnorableEffect{
			Label:              "Exile three cards from your graveyard: ignore it",
			ExileFromGraveyard: 3,
			Applies:            func(_ *Game, _ *Card, p uuid.UUID) bool { return true },
		}
	}
	t.Cleanup(func() { CatalogIgnorableEffect = prev })
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	aura := uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(Card{InstanceID: aura, Name: "Lost in Thought", TypeLine: "Enchantment — Aura",
			OracleID: lostOracle, Owner: opp.ID, Controller: opp.ID})
	})
	return g, me, aura
}

func lostYardCards(g *Game, p *Player, n int) []uuid.UUID {
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for i := 0; i < n; i++ {
			id := uuid.New()
			p.Graveyard.PushTop(Card{InstanceID: id, Name: "Filler", TypeLine: "Instant", Owner: p.ID, Controller: p.ID})
			ids = append(ids, id)
		}
	})
	return ids
}

// CR 116.2d: with fewer than three cards in the graveyard nothing is
// offered; with four, the player exiles the three they name and is
// ignoring the effect, and a second ignore is not offered.
func TestCR1162dIgnorePricedInGraveyardExile(t *testing.T) {
	g, me, aura := lostTable(t)
	lostYardCards(g, me, 2)
	var offers []IgnoreEffectOffer
	g.WithWriteLock(func() { offers = g.IgnoreEffectOffersLocked(me.ID) })
	if len(offers) != 0 {
		t.Fatalf("offered with two cards in the graveyard: %+v", offers)
	}
	more := lostYardCards(g, me, 2)
	g.WithWriteLock(func() { offers = g.IgnoreEffectOffersLocked(me.ID) })
	if len(offers) != 1 || offers[0].ExileCount != 3 || len(offers[0].ExileCandidates) != 4 || len(offers[0].Candidates) != 0 {
		t.Fatalf("offers = %+v, want one three-card exile offer over four cards", offers)
	}
	yard := offers[0].ExileCandidates
	// Two cards, a sacrifice, or a card not in the graveyard: refused,
	// nothing paid.
	for _, bad := range []SpecialActionParams{
		{ExileIDs: yard[:2]},
		{ExileIDs: yard[:3], SacrificeID: aura},
		{ExileIDs: []uuid.UUID{yard[0], yard[1], aura}},
		{ExileIDs: []uuid.UUID{yard[0], yard[0], yard[1]}},
	} {
		if err := g.PerformSpecialAction(me.ID, aura, SpecialActionIgnoreEffect, bad); err == nil {
			t.Fatalf("params %+v were accepted", bad)
		}
	}
	if me.Graveyard.Size() != 4 {
		t.Fatalf("a refused ignore exiled cards: graveyard %d", me.Graveyard.Size())
	}
	pick := []uuid.UUID{yard[0], more[1], yard[2]}
	if err := g.PerformSpecialAction(me.ID, aura, SpecialActionIgnoreEffect, SpecialActionParams{ExileIDs: pick}); err != nil {
		t.Fatalf("ignore: %v", err)
	}
	if me.Graveyard.Size() != 1 {
		t.Fatalf("graveyard %d, want 1 after exiling three", me.Graveyard.Size())
	}
	var ignored bool
	g.WithWriteLock(func() {
		ignored = g.EffectIgnoredForEffect(me.ID, findBattlefieldCard(g, aura))
		offers = g.IgnoreEffectOffersLocked(me.ID)
	})
	if !ignored || len(offers) != 0 {
		t.Fatalf("ignored %v, offers %+v: want ignored and no second offer", ignored, offers)
	}
}

// Exile ids on another kind are refused.
func TestExileIDsAreRefusedOnOtherSpecialActions(t *testing.T) {
	g, me, aura := lostTable(t)
	ids := lostYardCards(g, me, 3)
	err := g.PerformSpecialAction(me.ID, aura, SpecialActionPlot, SpecialActionParams{ExileIDs: ids})
	if !errors.Is(err, ErrInvalidParam) && err == nil {
		t.Fatal("a plot with exile ids was accepted")
	}
}
