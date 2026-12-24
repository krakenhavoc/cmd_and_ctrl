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

// #7643's audit: Worldspine Wurm shuffles itself into its library and
// Kozilek the whole graveyard as soon as either is put there, so neither
// is a graveyard use, and each says it leaves. Bone Rattler leaves too,
// but its exile pays (four Skeletons), and Paradox Kraken stays: both are
// still uses.
func TestCardLeavesGraveyard(t *testing.T) {
	g := buildActiveGame(t)
	for _, tc := range []struct {
		name, oracle string
		leaves, uses bool
	}{
		{"Worldspine Wurm", "254f87cc-e0c2-484d-b5e8-1ea8c366990c", true, false},
		{"Kozilek, Butcher of Truth", "7b8528b0-71eb-4c9e-bed9-aa2d2e84038f", true, false},
		{"Bone Rattler", "52014814-4086-465c-9a2e-a63aebc53d66", false, true},
		{"Paradox Kraken", "95019c17-996a-49c3-b7a7-5a1323e97135", false, true},
		{"Grizzly Bears", "14c8f55d-d177-4c25-a931-ebeb9e6062a0", false, false},
	} {
		c := rowsFixtureCard(tc.name, "Creature", tc.oracle, g.Seats[0].ID)
		if got := game.CardLeavesGraveyard(c); got != tc.leaves {
			t.Errorf("%s: leaves the graveyard %v, want %v", tc.name, got, tc.leaves)
		}
		if got := game.CardGraveyardUses(c) > 0; got != tc.uses {
			t.Errorf("%s: works from the graveyard %v, want %v", tc.name, got, tc.uses)
		}
	}
}
