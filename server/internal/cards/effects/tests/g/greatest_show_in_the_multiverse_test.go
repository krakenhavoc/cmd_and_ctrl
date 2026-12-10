package testsg

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// greatest_show_in_the_multiverse_test.go — S82 GAP12 (#6479): "As an
// additional cost to cast this spell, exile five instant and/or sorcery
// cards you own with the same artist and different names from outside the
// game." and its chapters' random free cast.

const greatestShowOracle = "9f020b18-83dd-4e95-a0a3-4e4f5d0dc6d0"

// showCard is an outside-the-game card with a printed artist credit.
func showCard(name, typeLine, artist string) game.Card {
	c := effectstest.WithManaCost(effectstest.OutsideCard(name, typeLine), "{1}")
	c.Printed = &game.PrintedFacts{Artist: artist}
	return c
}

// showSideboard is five instants and sorceries by Ana with different names
// (one credited jointly, "Ana & Bo"), a sixth Ana sorcery, a second copy of
// one name, an Ana creature and a Bo instant.
func showSideboard() []game.Card {
	return []game.Card{
		showCard("Spark One", "Instant", "Ana"),
		showCard("Spark Two", "Sorcery", "Ana"),
		showCard("Spark Three", "Instant", "Ana & Bo"),
		showCard("Spark Four", "Sorcery", "Ana"),
		showCard("Spark Five", "Instant", "Ana"),
		showCard("Spark Six", "Sorcery", "Ana"),
		showCard("Spark One", "Instant", "Ana"),
		showCard("Ana's Bear", "Creature — Bear", "Ana"),
		showCard("Bo's Bolt", "Instant", "Bo"),
	}
}

// sideIDs is the container's cards named `names`, the first of each name
// not already taken.
func sideIDs(t *testing.T, p *game.Player, names ...string) []uuid.UUID {
	t.Helper()
	var out []uuid.UUID
	for _, n := range names {
		found := uuid.Nil
		for _, c := range p.SideboardCards() {
			if c.Name == n && !slices.Contains(out, c.InstanceID) {
				found = c.InstanceID
				break
			}
		}
		if found == uuid.Nil {
			t.Fatalf("no card %q left outside the game", n)
		}
		out = append(out, found)
	}
	return out
}

func showGame(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewSideboardCatalogGame(t, 2, showSideboard()...)
	me := g.Seats[0]
	if g.Seats[g.Turn.ActiveSeat] != me {
		t.Fatal("the sideboard's owner is not the active player")
	}
	return g, me
}

func castShow(t *testing.T, g *game.Game, exile []uuid.UUID) (uuid.UUID, error) {
	t.Helper()
	return effectstest.CastWithTapParams(t, g, "Greatest Show in the Multiverse", "Artifact Enchantment — Saga", "{7}", greatestShowOracle,
		game.CastSpellParams{ExileIDs: exile})
}

var showFive = []string{"Spark One", "Spark Two", "Spark Three", "Spark Four", "Spark Five"}

func TestGreatestShowIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(greatestShowOracle)
	if !ok || spec.Name != "Greatest Show in the Multiverse" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
	ec := spec.AdditionalCost.ExileCards
	if ec == nil || ec.N != 5 || !ec.FromOutside() || !ec.SameArtist || !ec.DistinctNames || !ec.LinkToSource {
		t.Fatalf("additional cost = %+v", ec)
	}
	if len(spec.Triggered) != 3 {
		t.Fatalf("%d chapter triggers, want 3", len(spec.Triggered))
	}
}

// Five cards with a shared illustrator ("Ana & Bo" credits Ana) and
// different names pay the cost: they leave the container for exile while
// the Saga is cast, linked to the Saga it becomes, and chapter I offers one
// of them, drawn at random, to cast for free.
func TestGreatestShowExilesFiveAndChapterOneCastsOneFree(t *testing.T) {
	g, me := showGame(t)
	five := sideIDs(t, me, showFive...)
	show, err := castShow(t, g, five)
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	for _, id := range five {
		if !g.Exile.Contains(id) || me.Sideboard.Contains(id) {
			t.Fatalf("card %s was not exiled from outside the game by the cost", id)
		}
	}
	if len(me.SideboardCards()) != 4 {
		t.Errorf("%d cards left outside the game, want 4", len(me.SideboardCards()))
	}
	for i := 0; i < 8 && effectstest.ResolutionCastOfferFor(g, me.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			break
		}
	}
	saga, ok := effectstest.BattlefieldCard(g, show)
	if !ok {
		t.Fatal("the Saga did not resolve onto the battlefield")
	}
	linked := 0
	for _, c := range g.Exile.Cards {
		if c.ExiledWith.ID == show && c.ExiledWith.Epoch == saga.ObjectEpoch {
			linked++
		}
	}
	if linked != 5 {
		t.Fatalf("%d exiled cards are linked to the Saga, want 5", linked)
	}
	offer := effectstest.ResolutionCastOfferFor(g, me.ID)
	if offer == nil {
		t.Fatal("chapter I offered no free cast")
	}
	if len(offer.DiscardOptions) != 1 || !slices.Contains(five, offer.DiscardOptions[0]) {
		t.Fatalf("chapter I offers %v, want one of the five exiled cards", offer.DiscardOptions)
	}
	pick := offer.DiscardOptions[0]
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, pick, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("free cast of the chosen card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Exile.Contains(pick) {
		t.Error("the card cast is still in exile")
	}
}

// CR 601.2h: a countered Saga does not give the five back.
func TestGreatestShowCounteredStillExilesTheFive(t *testing.T) {
	g, me := showGame(t)
	five := sideIDs(t, me, showFive...)
	show, err := castShow(t, g, five)
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.CounterNow(t, g, show)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range five {
		if !g.Exile.Contains(id) {
			t.Errorf("card %s left exile when the Saga was countered", id)
		}
	}
}

// Every payment that breaks the clause is refused and moves nothing: four
// cards, a repeated name, a card by another artist, a creature card, and a
// card that is not outside the game.
func TestGreatestShowRefusesAPaymentThatBreaksTheClause(t *testing.T) {
	cases := []struct {
		name  string
		names []string
		extra func(g *game.Game, me *game.Player) uuid.UUID
	}{
		{name: "four cards", names: showFive[:4]},
		{name: "a repeated name", names: []string{"Spark One", "Spark One", "Spark Two", "Spark Three", "Spark Four"}},
		{name: "another artist", names: []string{"Spark One", "Spark Two", "Spark Four", "Spark Five", "Bo's Bolt"}},
		{name: "a creature card", names: []string{"Spark One", "Spark Two", "Spark Four", "Spark Five", "Ana's Bear"}},
		{name: "a graveyard card", names: showFive[:4], extra: func(g *game.Game, me *game.Player) uuid.UUID {
			c := showCard("Spark Seven", "Instant", "Ana")
			c.Owner, c.Controller = me.ID, me.ID
			me.Graveyard.PushTop(c)
			return c.InstanceID
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me := showGame(t)
			ids := sideIDs(t, me, tc.names...)
			if tc.extra != nil {
				ids = append(ids, tc.extra(g, me))
			}
			before := len(me.SideboardCards())
			_, err := castShow(t, g, ids)
			if err == nil {
				t.Fatal("the cast was accepted")
			}
			if !errors.Is(err, game.ErrInvalidParam) && !errors.Is(err, game.ErrCardNotFound) {
				t.Fatalf("cast = %v, want a refused payment", err)
			}
			if len(me.SideboardCards()) != before || g.Exile.Size() != 0 {
				t.Error("a refused payment moved cards")
			}
		})
	}
}

// CR 118.3: with no five that share an artist and have different names
// outside the game, the cost can't be paid, and the engine's own payment
// pick finds none; with them, it finds a legal five.
func TestGreatestShowPayableOnlyWithASharedArtistFive(t *testing.T) {
	short := []game.Card{
		showCard("Spark One", "Instant", "Ana"),
		showCard("Spark Two", "Sorcery", "Ana"),
		showCard("Spark Three", "Instant", "Ana"),
		showCard("Spark Four", "Sorcery", "Ana"),
		showCard("Spark One", "Instant", "Ana"),
		showCard("Bo's Bolt", "Instant", "Bo"),
	}
	g := effectstest.NewSideboardCatalogGame(t, 2, short...)
	me := g.Seats[0]
	spec, _ := effects.Lookup(greatestShowOracle)
	ec := spec.AdditionalCost.ExileCards
	g.WithWriteLock(func() {
		if g.ExileCostPayableForEffect(me.ID, uuid.Nil, ec) || g.ExileCostSetPickForEffect(me.ID, uuid.Nil, ec) != nil {
			t.Error("four Ana names and a Bo card were read as payable")
		}
	})

	g2, me2 := showGame(t)
	g2.WithWriteLock(func() {
		pick := g2.ExileCostSetPickForEffect(me2.ID, uuid.Nil, ec)
		if len(pick) != 5 || !g2.ExileCostPayableForEffect(me2.ID, uuid.Nil, ec) {
			t.Fatalf("pick = %v, want five", pick)
		}
	})
	var pick []uuid.UUID
	g2.WithWriteLock(func() { pick = g2.ExileCostSetPickForEffect(me2.ID, uuid.Nil, ec) })
	if _, err := castShow(t, g2, pick); err != nil {
		t.Fatalf("the engine's own pick was refused: %v", err)
	}
}
