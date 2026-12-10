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

// --- the card database as the pool (ADR 0198) ---------------------------

// showCollection is a card database whose cards know their printings: a
// card may have a printing by another artist than its default one.
type showCollection struct {
	effectstest.TestCollection
	alt map[string]game.Card // name → its printing by the other artist
}

func (c showCollection) PrintingByArtist(name, artist string) (game.Card, bool) {
	if base, ok := c.Named(name); ok && game.ArtBy(&base, artist) {
		return base, true
	}
	if p, ok := c.alt[name]; ok && game.ArtBy(&p, artist) {
		return p, true
	}
	return game.Card{}, false
}

func dbShowCard(name, typeLine, artist string) game.Card {
	c := effectstest.DbCard(name, typeLine, "")
	c.ManaCost = "{1}"
	c.Printed = &game.PrintedFacts{Artist: artist}
	return c
}

// installShowCollection: five Ana instants and sorceries, one of them
// ("Spark Two") printed by default with Bo's art and with an Ana printing
// too, plus a Bo instant and an Ana creature.
func installShowCollection(t *testing.T) {
	t.Helper()
	prev := game.OutsideCollection
	altTwo := dbShowCard("Spark Two", "Sorcery", "Ana")
	game.OutsideCollection = showCollection{
		TestCollection: effectstest.TestCollection{Cards: []game.Card{
			dbShowCard("Spark One", "Instant", "Ana"),
			dbShowCard("Spark Two", "Sorcery", "Bo"),
			dbShowCard("Spark Three", "Instant", "Ana & Bo"),
			dbShowCard("Spark Four", "Sorcery", "Ana"),
			dbShowCard("Spark Five", "Instant", "Ana"),
			dbShowCard("Bo's Bolt", "Instant", "Bo"),
			dbShowCard("Ana's Bear", "Creature — Bear", "Ana"),
		}},
		alt: map[string]game.Card{"Spark Two": altTwo},
	}
	t.Cleanup(func() { game.OutsideCollection = prev })
}

// showInHand puts Greatest Show in the active player's hand at their main
// phase, in a game whose decks have no sideboard.
func showInHand(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewSideboardCatalogGame(t, 2)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ToMain(t, g)
	c := game.NewCard("Greatest Show in the Multiverse", me.ID)
	c.TypeLine, c.ManaCost, c.OracleID = "Artifact Enchantment — Saga", "{7}", greatestShowOracle
	c.Controller = me.ID
	me.Hand.PushTop(c)
	return g, me, c.InstanceID
}

// A deck with no sideboard names its cards: the artist first, then the
// cards by that artist. The pick offers only instants and sorceries with a
// printing by the artist, mints each as that printing, and the five then
// pay the cost from the container.
func TestGreatestShowNamesItsCardsFromTheDatabaseByArtist(t *testing.T) {
	installShowCollection(t)
	g, me, show := showInHand(t)
	if err := g.CastSpell(me.ID, show, game.CastSpellParams{}); err == nil {
		t.Fatal("cast with nothing outside the game was accepted")
	}
	var can bool
	g.WithWriteLock(func() { can = g.CanNameOutsideCostCardsLocked(me.ID, show) })
	if !can {
		t.Fatal("a seat with no sideboard may not name the cost's cards")
	}
	if err := g.NameOutsideCostCards(me.ID, show); err != nil {
		t.Fatalf("outside_cost_name: %v", err)
	}
	if err := g.NameOutsideCostCards(me.ID, show); err == nil {
		t.Error("a second naming was opened while the first is open")
	}
	effectstest.AnswerWord(t, g, me.ID, "Ana")
	pick := effectstest.LatestCollectionPickFor(g, me.ID)
	if pick == nil {
		t.Fatal("no collection pick followed the artist")
	}
	if pick.ChooseMax != 5 || !game.OutsidePickNamesDiffer(pick.PickThen) {
		t.Fatalf("pick max %d, distinct names %v", pick.ChooseMax, game.OutsidePickNamesDiffer(pick.PickThen))
	}
	for _, n := range pick.CollectionSuggestions {
		if n == "Bo's Bolt" || n == "Ana's Bear" {
			t.Errorf("the pick suggests %q", n)
		}
	}
	if !slices.Contains(pick.CollectionSuggestions, "Spark Two") {
		t.Errorf("suggestions %v miss Spark Two, which has an Ana printing", pick.CollectionSuggestions)
	}
	for _, bad := range [][]string{{"Bo's Bolt"}, {"Ana's Bear"}, {"Spark One", "Spark One"}} {
		if err := g.ResolveOutsideCollection(pick.ID, me.ID, bad); err == nil {
			t.Errorf("the pick accepted %v", bad)
		}
	}
	if err := g.ResolveOutsideCollection(pick.ID, me.ID, showFive); err != nil {
		t.Fatalf("naming the five: %v", err)
	}
	if got := len(me.SideboardCards()); got != 5 {
		t.Fatalf("%d cards minted outside the game, want 5", got)
	}
	two := effectstest.SideCardID(me, "Spark Two")
	for _, c := range me.SideboardCards() {
		if c.InstanceID == two && c.PrintedArtist() != "Ana" {
			t.Errorf("Spark Two was minted as the printing by %q, want Ana's", c.PrintedArtist())
		}
	}
	five := sideIDs(t, me, showFive...)
	if err := g.CastSpell(me.ID, show, game.CastSpellParams{ExileIDs: five}); err != nil {
		t.Fatalf("cast with the five named: %v", err)
	}
	for _, id := range five {
		if !g.Exile.Contains(id) {
			t.Errorf("card %s was not exiled by the cost", id)
		}
	}
}

// A seated sideboard is the pool: nothing is named from the database, and
// a card not in the hand names nothing either.
func TestGreatestShowNamingIsForTheDatabasePoolOnly(t *testing.T) {
	installShowCollection(t)
	g, me := showGame(t)
	effectstest.ToMain(t, g)
	c := game.NewCard("Greatest Show in the Multiverse", me.ID)
	c.TypeLine, c.ManaCost, c.OracleID = "Artifact Enchantment — Saga", "{7}", greatestShowOracle
	me.Hand.PushTop(c)
	if err := g.NameOutsideCostCards(me.ID, c.InstanceID); !errors.Is(err, game.ErrNoPlayPermission) {
		t.Errorf("naming with a seated sideboard = %v, want ErrNoPlayPermission", err)
	}
	g2, me2, _ := showInHand(t)
	if err := g2.NameOutsideCostCards(me2.ID, uuid.New()); !errors.Is(err, game.ErrNoPlayPermission) {
		t.Errorf("naming for a card not in hand = %v, want ErrNoPlayPermission", err)
	}
}
