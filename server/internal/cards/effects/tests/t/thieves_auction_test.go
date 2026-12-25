package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// thieves_auction_test.go — Thieves' Auction (8ED, S82, #5607), played
// through the real catalog entry: the sequential, keyed per-seat choice over
// the exiled cards, round the table until the pool is empty.

const oThievesAuction = "230ee0b4-eb75-457f-b171-72d585cfb5aa"

func TestThievesAuctionIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(oThievesAuction)
	if !ok {
		t.Fatal("Thieves' Auction is not registered")
	}
	if spec.Name != "Thieves' Auction" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// thievesAuctionTable puts five named nontoken permanents and one token on
// the battlefield, spread over the four seats, with nothing else there.
func thievesAuctionTable(t *testing.T) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	if n := len(g.Battlefield.Cards); n != 0 {
		t.Fatalf("the harness starts with %d permanents, want none", n)
	}
	put := func(seat int, name, typeLine string) {
		p := g.Seats[seat]
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine,
			Power: 1, Toughness: 1, Owner: p.ID, Controller: p.ID})
	}
	put(0, "Relic A", "Artifact")
	put(0, "Soldier Token", "Token Creature — Soldier")
	put(1, "Bear B", "Creature — Bear")
	put(1, "Wall B", "Creature — Wall")
	put(2, "Idol C", "Enchantment")
	put(3, "Golem D", "Artifact Creature — Golem")
	effectstest.FloatMana(t, g, g.Seats[0], "{C}{C}{C}{C}{R}{R}{R}")
	effectstest.CastCatalogSpell(t, g, "Thieves' Auction", "Sorcery", oThievesAuction, nil)
	effectstest.PassPriorityAroundTable(t, g)
	return g, g.Seats[0].ID
}

func thievesAuctionOnBattlefield(g *game.Game, name string) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Name == name {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

func thievesAuctionPickByName(t *testing.T, g *game.Game, who uuid.UUID, name string) *game.PendingChoice {
	t.Helper()
	p := effectstest.Cmdr2WaitForChooseCards(t, g, who)
	for _, id := range p.ChooseCards {
		if c, ok := g.LookupCardForEffect(id); ok && c.Name == name {
			if err := g.ResolveChooseCards(p.ID, who, []uuid.UUID{id}); err != nil {
				t.Fatalf("pick %s: %v", name, err)
			}
			return p
		}
	}
	t.Fatalf("%s was not offered (offered %d cards)", name, len(p.ChooseCards))
	return nil
}

// CR 101.4: starting with the caster, each player in turn order chooses one
// exiled card and puts it onto the battlefield tapped under their control;
// the process repeats until every card exiled this way has been chosen. A
// token is not exiled at all ("all nontoken permanents") and is never offered.
func TestThievesAuctionWalksTheTableUntilEveryExiledCardIsChosen(t *testing.T) {
	g, me := thievesAuctionTable(t)
	s := g.Seats
	first := effectstest.Cmdr2WaitForChooseCards(t, g, me)
	if thievesAuctionOnBattlefield(g, "Relic A") != nil {
		t.Fatal("the nontoken permanents were not exiled")
	}
	if thievesAuctionOnBattlefield(g, "Soldier Token") == nil {
		t.Fatal("the token was exiled: \"all nontoken permanents\"")
	}
	if len(first.ChooseCards) != 5 {
		t.Fatalf("the caster was offered %d cards, want the 5 nontoken ones", len(first.ChooseCards))
	}
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, s[1].ID) != nil {
		t.Fatal("the next player was asked before the caster chose")
	}
	picks := []struct {
		seat int
		name string
	}{
		{0, "Golem D"}, // the caster takes an opponent's card
		{1, "Relic A"},
		{2, "Bear B"},
		{3, "Idol C"},
		{0, "Wall B"}, // round two: the caster again, with one card left
	}
	for i, pk := range picks {
		p := thievesAuctionPickByName(t, g, s[pk.seat].ID, pk.name)
		if want := 5 - i; len(p.ChooseCards) != want {
			t.Fatalf("pick %d (%s): %d cards offered, want %d", i, pk.name, len(p.ChooseCards), want)
		}
		// #8329: each pick enters tapped under its chooser's control.
		if p.ChooseDestination != game.ChooseOntoBattlefieldTapped {
			t.Errorf("pick %d: destination %q, want %q", i, p.ChooseDestination, game.ChooseOntoBattlefieldTapped)
		}
		c := thievesAuctionOnBattlefield(g, pk.name)
		if c == nil {
			t.Fatalf("%s is not on the battlefield after it was chosen", pk.name)
		}
		if !c.Tapped || c.Controller != s[pk.seat].ID {
			t.Fatalf("%s: tapped %v, controller seat %v; want tapped under the chooser's control", pk.name, c.Tapped, pk.seat)
		}
	}
	for _, p := range s {
		if q := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, p.ID); q != nil {
			t.Fatalf("a pick is still open after the pool emptied: %+v", q.ChooseCards)
		}
	}
	if tok := thievesAuctionOnBattlefield(g, "Soldier Token"); tok == nil || tok.Controller != me {
		t.Fatal("the token did not stay where it was")
	}
}

// A pick must be one card of the pool, made by the player asked.
func TestThievesAuctionRefusesAnOutsidePickAndAnotherSeat(t *testing.T) {
	g, me := thievesAuctionTable(t)
	p := effectstest.Cmdr2WaitForChooseCards(t, g, me)
	if err := g.ResolveChooseCards(p.ID, g.Seats[1].ID, []uuid.UUID{p.ChooseCards[0]}); err == nil {
		t.Fatal("another player answered the caster's pick")
	}
	if err := g.ResolveChooseCards(p.ID, me, []uuid.UUID{uuid.New()}); err == nil {
		t.Fatal("a card outside the pool was accepted")
	}
	if err := g.ResolveChooseCards(p.ID, me, nil); err == nil {
		t.Fatal("choosing nothing was accepted")
	}
	if err := g.ResolveChooseCards(p.ID, me, p.ChooseCards[:2]); err == nil {
		t.Fatal("two cards were accepted")
	}
}

// The walk is data: a table restored strictly while a later seat is choosing
// carries on with the same order and the same pool.
func TestThievesAuctionSurvivesARestoreMidWalk(t *testing.T) {
	g, _ := thievesAuctionTable(t)
	s := g.Seats
	thievesAuctionPickByName(t, g, s[0].ID, "Idol C")
	thievesAuctionPickByName(t, g, s[1].ID, "Golem D")
	g = effectstest.RestoreRoundTrip(t, g, true)
	s = g.Seats
	p := thievesAuctionPickByName(t, g, s[2].ID, "Relic A")
	if len(p.ChooseCards) != 3 {
		t.Fatalf("after the restore seat 2 was offered %d cards, want 3", len(p.ChooseCards))
	}
	thievesAuctionPickByName(t, g, s[3].ID, "Wall B")
	thievesAuctionPickByName(t, g, s[0].ID, "Bear B")
	for _, want := range []struct {
		seat int
		name string
	}{{0, "Idol C"}, {1, "Golem D"}, {2, "Relic A"}, {3, "Wall B"}, {0, "Bear B"}} {
		c := thievesAuctionOnBattlefield(g, want.name)
		if c == nil || !c.Tapped || c.Controller != s[want.seat].ID {
			t.Fatalf("%s did not end tapped under seat %d's control", want.name, want.seat)
		}
	}
}
