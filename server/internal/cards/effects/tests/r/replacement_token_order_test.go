package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// replacement_token_order_test.go — #7946: a token creation's CR 616.1
// prompt suggests the order with the most tokens, when a declared "plus an
// additional <token>" meets a declared doubler.

// tokensOf is how many tokens of the subtype `controller` has.
func tokensOf(g *game.Game, controller uuid.UUID, subtype string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.HasSubtype(subtype) {
			n++
		}
	}
	return n
}

func TestSuggestedTokenOrders(t *testing.T) {
	cases := []struct {
		name  string
		cards []string // under seat 0
		first string
		why   string
		want  map[string]int
	}{
		// The issue's audit row (seed 3939105): adder first makes 4, not 3.
		{"Xorn before Doubling Season", []string{"Doubling Season", "Xorn"},
			"Xorn", "most tokens: 4 instead of 3", map[string]int{"Treasure": 4}},
		{"Peregrin Took before Parallel Lives", []string{"Parallel Lives", "Peregrin Took"},
			"Peregrin Took", "most tokens: 4 instead of 3", map[string]int{"Treasure": 2, "Food": 2}},
		{"an adder before two doublers", []string{"Doubling Season", "Anointed Procession", "Xorn"},
			"Xorn", "most tokens: 8 instead of 5", map[string]int{"Treasure": 8}},
		{"two adders", []string{"Xorn", "Jolene, the Plunder Queen"},
			"Xorn", "every order gives the same result", map[string]int{"Treasure": 3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0].ID
			ids := map[string]string{}
			for _, n := range tc.cards {
				ids[n] = seedReplacementCard(t, g, n, me).String()
			}
			if err := effects.TreasureTokens(g, me, 1); err != nil {
				t.Fatal(err)
			}
			for _, seat := range g.Seats[:2] {
				got, why := suggestedOrder(t, g, seat.ID)
				if len(got) != len(tc.cards) || got[0] != ids[tc.first] || why != tc.why {
					t.Errorf("suggested %v (%s), want %s first of %v (%s)", got, why, tc.first, ids, tc.why)
				}
			}
			acceptSuggestion(t, g)
			for subtype, n := range tc.want {
				if got := tokensOf(g, me, subtype); got != n {
					t.Errorf("%d %s tokens, want %d", got, subtype, n)
				}
			}
		})
	}
}

// A restored prompt suggests the same order.
func TestARestoredTokenPromptKeepsItsSuggestion(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0].ID
	seedReplacementCard(t, g, "Doubling Season", me)
	xorn := seedReplacementCard(t, g, "Xorn", me).String()
	if err := effects.TreasureTokens(g, me, 1); err != nil {
		t.Fatal(err)
	}
	g = effectstest.RestoreRoundTrip(t, g, true)
	if got, why := suggestedOrder(t, g, me); len(got) != 2 || got[0] != xorn || why != "most tokens: 4 instead of 3" {
		t.Errorf("restored: suggested %v (%s), want Xorn %s first", got, why, xorn)
	}
	acceptSuggestion(t, g)
	if n := tokensOf(g, me, "Treasure"); n != 4 {
		t.Errorf("%d Treasures, want 4", n)
	}
}

// An effect the game can't play out leaves the prompt without a suggestion.
func TestNoTokenSuggestionBesideAnUndeclaredEffect(t *testing.T) {
	cases := map[string][]string{
		"Chatterfang's 'that many' Squirrels": {"Doubling Season", "Xorn", "Chatterfang, Squirrel General"},
		"Academy Manufactor's rewrite":        {"Doubling Season", "Xorn", "Academy Manufactor"},
	}
	for name, cards := range cases {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0].ID
			for _, n := range cards {
				seedReplacementCard(t, g, n, me)
			}
			if err := effects.TreasureTokens(g, me, 1); err != nil {
				t.Fatal(err)
			}
			if got, why := suggestedOrder(t, g, me); got != nil || why != "" {
				t.Errorf("suggested %v (%s), want nothing", got, why)
			}
		})
	}
}
