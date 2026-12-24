package testsr

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// replacement_order_suggest_test.go — #7556: the order a CR 616 prompt
// suggests, with the real cards of the issue's table.

// suggestedOrder is the open order prompt's suggestion as `viewer` reads
// it, by source card, with its reason.
func suggestedOrder(t *testing.T, g *game.Game, viewer uuid.UUID) (cards []string, why string) {
	t.Helper()
	for _, c := range protocol.ViewOfGameFor(g, viewer.String()).PendingChoices {
		if c.Kind != string(game.PendingChoiceReplacementOrder) {
			continue
		}
		for _, id := range c.ReplacementOrderSuggested {
			i := slices.IndexFunc(c.ReplacementOptions, func(o protocol.ReplacementOptionView) bool { return o.ID == id })
			if i < 0 {
				t.Fatalf("the suggestion names %s, which is no option", id)
			}
			cards = append(cards, c.ReplacementOptions[i].SourceCardID)
		}
		return cards, c.ReplacementOrderSuggestedWhy
	}
	t.Fatal("no replacement order prompt is open")
	return nil, ""
}

// acceptSuggestion answers the open order prompt with its suggestion.
func acceptSuggestion(t *testing.T, g *game.Game) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoiceReplacementOrder {
			order, _ := c.ReplacementOrderSuggestion()
			if err := g.ResolveReplacementOrder(c.ID, c.Chooser, order); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("no replacement order prompt is open")
}

func redBear(g *game.Game, controller uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Red Bear", TypeLine: "Creature — Bear", Colors: []string{"R"},
		Power: 2, Toughness: 9, PrintedPTKnown: true, Owner: controller, Controller: controller,
	})
}

func TestSuggestedDamageOrders(t *testing.T) {
	cases := []struct {
		name   string
		cards  []string // under seat 0
		target int      // the seat dealt the damage, by the other seat's source
		amount int
		first  string
		why    string
		dealt  int
	}{
		{"halve before doubling", []string{"Furnace of Rath", "Gisela, Blade of Goldnight"}, 0, 5,
			"Gisela, Blade of Goldnight", "least damage: 4 instead of 5", 4},
		{"prevent 1 before doubling", []string{"Furnace of Rath", "Urza's Armor"}, 0, 5,
			"Urza's Armor", "least damage: 8 instead of 9", 8},
		// The opponent dealt the damage chooses, so Gisela's double goes
		// before Torbran's 2 and not after it.
		{"double before plus 2", []string{"Torbran, Thane of Red Fell", "Gisela, Blade of Goldnight"}, 1, 5,
			"Gisela, Blade of Goldnight", "least damage: 12 instead of 14", 12},
		{"an even amount", []string{"Furnace of Rath", "Gisela, Blade of Goldnight"}, 0, 4,
			"Furnace of Rath", "every order gives the same result", 4},
		{"a double and a triple", []string{"Furnace of Rath", "City on Fire"}, 1, 2,
			"Furnace of Rath", "every order gives the same result", 12},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			ids := map[string]string{}
			for _, n := range tc.cards {
				ids[n] = seedReplacementCard(t, g, n, g.Seats[0].ID).String()
			}
			victim := g.Seats[tc.target]
			before := victim.Life
			if err := g.DealDamageToPlayerForEffect(redBear(g, g.Seats[1-tc.target].ID), victim.ID, tc.amount); err != nil {
				t.Fatal(err)
			}
			for _, seat := range g.Seats[:2] {
				got, why := suggestedOrder(t, g, seat.ID)
				if len(got) != len(tc.cards) || got[0] != ids[tc.first] || why != tc.why {
					t.Errorf("suggested %v (%s), want %s first of %v (%s)", got, why, tc.first, ids, tc.why)
				}
			}
			acceptSuggestion(t, g)
			if lost := before - victim.Life; lost != tc.dealt {
				t.Errorf("%d damage, want %d", lost, tc.dealt)
			}
		})
	}
}

// Palisade Giant takes the damage in every order, so the halving still goes
// before the doubling, and a restored prompt suggests the same.
func TestARedirectionToOneRecipientKeepsTheSuggestion(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	giant := seedReplacementCard(t, g, "Palisade Giant", me.ID)
	i := slices.IndexFunc(g.Battlefield.Cards, func(c game.Card) bool { return c.InstanceID == giant })
	g.Battlefield.Cards[i].TypeLine = "Creature — Giant Soldier"
	g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness, g.Battlefield.Cards[i].PrintedPTKnown = 2, 7, true
	furnace := seedReplacementCard(t, g, "Furnace of Rath", me.ID).String()
	gisela := seedReplacementCard(t, g, "Gisela, Blade of Goldnight", me.ID).String()
	if err := g.DealDamageToPlayerForEffect(redBear(g, g.Seats[1].ID), me.ID, 5); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"live", "restored"} {
		got, why := suggestedOrder(t, g, me.ID)
		if len(got) != 3 || slices.Index(got, gisela) > slices.Index(got, furnace) || why != "least damage: 4 instead of 5" {
			t.Errorf("%s: suggested %v (%s), want Gisela %s before the Furnace %s", name, got, why, gisela, furnace)
		}
		g = effectstest.RestoreRoundTrip(t, g, true)
	}
	acceptSuggestion(t, g)
	c, _ := g.LookupCardForEffect(giant)
	if c.DamageMarked != 4 || g.Seats[0].Life != 40 {
		t.Errorf("the Giant has %d damage and its controller %d life, want 4 and 40", c.DamageMarked, g.Seats[0].Life)
	}
}

func TestSuggestedCounterOrders(t *testing.T) {
	cases := []struct {
		name    string
		cards   []string // under seat 0
		counter string
		placer  int
		amount  int
		first   string
		why     string
		want    int
	}{
		{"add before doubling", []string{"Branching Evolution", "Ozolith, the Shattered Spire"}, game.CounterPlusOne, 0, 1,
			"Ozolith, the Shattered Spire", "most counters: 4 instead of 3", 4},
		{"add before two doublers", []string{"Branching Evolution", "Vorinclex, Monstrous Raider", "Hardened Scales"}, game.CounterPlusOne, 0, 1,
			"Hardened Scales", "most counters: 8 instead of 5", 8},
		{"an opponent's -1/-1", []string{"Doubling Season", "Vorinclex, Monstrous Raider"}, game.CounterMinusOne, 1, 1,
			"Vorinclex, Monstrous Raider", "fewest counters: 0 instead of 1", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			ids := map[string]string{}
			for _, n := range tc.cards {
				ids[n] = seedReplacementCard(t, g, n, g.Seats[0].ID).String()
			}
			bear := redBear(g, g.Seats[0].ID)
			if err := g.AddCounterByForEffect(g.Seats[tc.placer].ID, bear, tc.counter, tc.amount); err != nil {
				t.Fatal(err)
			}
			got, why := suggestedOrder(t, g, g.Seats[0].ID)
			if len(got) != len(tc.cards) || got[0] != ids[tc.first] || why != tc.why {
				t.Errorf("suggested %v (%s), want %s first of %v (%s)", got, why, tc.first, ids, tc.why)
			}
			acceptSuggestion(t, g)
			if n := effectstest.CountersOn(g, bear, tc.counter); n != tc.want {
				t.Errorf("%d counters, want %d", n, tc.want)
			}
		})
	}
}

// Nothing is suggested when the better result is not certain, or an effect
// is not one the game can play out.
func TestNoSuggestionWhenItIsNotCertain(t *testing.T) {
	giselaBoard := func(t *testing.T, g *game.Game) {
		seedReplacementCard(t, g, "Furnace of Rath", g.Seats[0].ID)
		seedReplacementCard(t, g, "Gisela, Blade of Goldnight", g.Seats[0].ID)
	}
	cases := []struct {
		name  string
		event func(t *testing.T, g *game.Game) error
	}{
		{"your own source and your own creature", func(t *testing.T, g *game.Game) error {
			giselaBoard(t, g)
			return g.DealDamageToCreatureForEffect(redBear(g, g.Seats[0].ID), redBear(g, g.Seats[0].ID), 5)
		}},
		{"a creature that wants to be dealt damage", func(t *testing.T, g *game.Game) error {
			giselaBoard(t, g)
			return g.DealDamageToCreatureForEffect(redBear(g, g.Seats[1].ID), seedReplacementCard(t, g, "Boros Reckoner", g.Seats[0].ID), 5)
		}},
		{"a charge counter", func(t *testing.T, g *game.Game) error {
			seedReplacementCard(t, g, "Doubling Season", g.Seats[0].ID)
			seedReplacementCard(t, g, "Winding Constrictor", g.Seats[0].ID)
			return g.AddCounterByForEffect(g.Seats[0].ID, redBear(g, g.Seats[0].ID), game.CounterCharge, 1)
		}},
		{"your own -1/-1", func(t *testing.T, g *game.Game) error {
			seedReplacementCard(t, g, "Doubling Season", g.Seats[0].ID)
			seedReplacementCard(t, g, "Winding Constrictor", g.Seats[0].ID)
			return g.AddCounterByForEffect(g.Seats[0].ID, redBear(g, g.Seats[0].ID), game.CounterMinusOne, 1)
		}},
		{"an exile and an exile with a counter", func(t *testing.T, g *game.Game) error {
			seedReplacementCard(t, g, "Rest in Peace", g.Seats[0].ID)
			seedReplacementCard(t, g, "Dauthi Voidwalker", g.Seats[0].ID)
			return g.DestroyPermanentForEffect(redBear(g, g.Seats[1].ID))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			if err := tc.event(t, g); err != nil {
				t.Fatal(err)
			}
			for _, seat := range g.Seats[:2] {
				if got, why := suggestedOrder(t, g, seat.ID); got != nil || why != "" {
					t.Errorf("suggested %v (%s), want nothing", got, why)
				}
			}
		})
	}
}
