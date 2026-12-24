package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7147: Dread Return says it is cast from the graveyard; Zombify does not.
func TestCardCastsFromGraveyard(t *testing.T) {
	g := buildActiveGame(t)
	for _, tc := range []struct {
		name, oracle string
		want         bool
	}{
		{"Dread Return", "352b64d2-2ae5-44ee-a64f-94932ef545d3", true},
		{"Tower", "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", false},
	} {
		c := rowsFixtureCard(tc.name, "Sorcery", tc.oracle, g.Seats[0].ID)
		if got := game.CardCastsFromGraveyard(c); got != tc.want {
			t.Errorf("%s: casts from graveyard %v, want %v", tc.name, got, tc.want)
		}
	}
}

// #7566: what a card does in the graveyard besides a cast. Hellspark
// Elemental's unearth, Bloodghast's landfall return and Golgari Thug's
// dredge count; Grizzly Bears has none.
func TestCardGraveyardUses(t *testing.T) {
	g := buildActiveGame(t)
	for _, tc := range []struct {
		name, oracle string
		want         bool
	}{
		{"Hellspark Elemental", "a7ba88c6-81e7-4ab7-9c9b-308831e56833", true},
		{"Bloodghast", "e97f9c2b-b41e-4f36-9245-77c0ac125647", true},
		{"Golgari Thug", "a426a258-fd8b-489c-8642-9868ee47de85", true},
		{"Grizzly Bears", "14c8f55d-d177-4c25-a931-ebeb9e6062a0", false},
	} {
		c := rowsFixtureCard(tc.name, "Creature", tc.oracle, g.Seats[0].ID)
		if got := game.CardGraveyardUses(c) > 0; got != tc.want {
			t.Errorf("%s: works from the graveyard %v, want %v", tc.name, got, tc.want)
		}
	}
}
