package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7330: a card that asks for more than one mana of a colour says so, and
// the count reaches the planner's hook. Vantress Paladin is the card of
// the issue's board: a second Island bought it nothing.
func TestColourReadersDeclareHowMuchTheyAskFor(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		want         int
	}{
		{"Vantress Paladin", "1965ca0e-1357-4437-82d3-1a78353ab5f1", 3},
		{"Slaying Fire", effectstest.SlayingFireOracle, 3},
		{"Sundering Stroke", "9c348bc7-e6e1-40a2-9798-6d2c4a2d8e72", 7},
		{"Soul Burn", "063b0f5d-af27-4681-87b9-b553f6887061", game.WantsEveryColoredMana},
		{"Gruul Scrapper", effectstest.WishGruulScrapper, 0},
	} {
		if len(game.CatalogWantsColors(tc.oracle)) == 0 {
			t.Errorf("%s reads no colour; is the oracle ID right?", tc.name)
		}
		if got := game.CatalogWantsColorCount(tc.oracle); got != tc.want {
			t.Errorf("%s asks for %d mana of its colour, want %d", tc.name, got, tc.want)
		}
	}
}
