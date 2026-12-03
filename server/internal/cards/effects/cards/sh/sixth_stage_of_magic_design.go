package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sixth Stage of Magic Design — Enchantment {1}{W}{W} (Unknown Event, S82 gap7
// f165, #6479):
//
//	"All creatures are legendary.
//	 Creatures with a black or silver expansion symbol get +1/+1.
//	 Creatures without a black or silver expansion symbol get +2/+2."
//
// The first line is a layer 4 supertype grant to every creature of every player
// (CR 205.4b, CR 613.1d), so the legend rule applies through the layered view.
// An expansion symbol is coloured by the rarity of the printing the card shows
// (black common, silver uncommon, gold rare, mythic orange): the other two lines
// read game.PrintedFacts.Rarity (S7-10). A creature with no printing (a token, a
// copy) has no symbol at all, so it has no black or silver one and gets +2/+2.
//
// No simplification.
func init() {
	creature := func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }
	pump := func(label string, silver bool, n int) game.StaticAbility {
		return game.StaticAbility{
			Label:    label,
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && effects.ExpansionSymbolIsBlackOrSilver(target) == silver
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Power += n
				c.Toughness += n
			},
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "4c747f2d-613d-4f11-81f9-d15dab3b7967",
		Name:         "Sixth Stage of Magic Design",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label:     "All creatures are legendary.",
				Layer:     game.Layer4Type,
				AppliesTo: creature,
				Apply:     effects.BecomeLegendary,
			},
			pump("Creatures with a black or silver expansion symbol get +1/+1.", true, 1),
			pump("Creatures without a black or silver expansion symbol get +2/+2.", false, 2),
		},
	})
}
