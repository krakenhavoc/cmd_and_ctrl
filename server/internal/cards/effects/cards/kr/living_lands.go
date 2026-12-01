package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Living Lands — Enchantment {3}{G} (Limited Edition Alpha, S82 OLD batch 905, #5642):
//
//	"All Forests are 1/1 creatures that are still lands."
//
// Living Plane's two layers over every Forest instead of every land: layer 4
// adds the creature type, keeping every other type and subtype, and layer 7b
// sets the base power and toughness to 1/1. "Forest" is a word of this card's
// text (CR 612.2), and a land with the Forest subtype counts, basic or not.
// The Forests are summoning sick the turn they become creatures if they came
// under a player's control this turn (CR 302.6).
//
// No simplification.
func init() {
	allForests := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsLand() && source != nil && target.HasSubtype(source.TextSubtype("Forest"))
	}
	effects.Register(effects.Spec{
		OracleID:     "8f0179fe-6d7d-49cc-ab06-d3b402c6fc8d",
		Name:         "Living Lands",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Layer:     game.Layer4Type,
				AppliesTo: allForests,
				Apply:     effects.OldB643AddCreatureType,
			},
			{
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7B_Set,
				AppliesTo: allForests,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power, c.Toughness = 1, 1
				},
			},
		},
	})
}
