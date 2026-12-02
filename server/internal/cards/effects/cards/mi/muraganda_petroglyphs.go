package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Muraganda Petroglyphs — Enchantment {3}{G} (Future Sight, #5594):
//
//	"Creatures with no abilities get +2/+2."
//
// A layer 7c modify over every creature, any controller's, that has no
// abilities as it is now (Card.HasNoAbilities, Ruxa's read): no keyword, no
// granted ability, and no printed ability that an ability-removing effect has
// not taken away. A creature that gains an ability loses the bonus.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6eff050-f1f6-49ce-a92e-1d1e13e51084",
		Name:         "Muraganda Petroglyphs",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:    "Creatures with no abilities get +2/+2.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && target.HasNoAbilities()
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Power += 2
				c.Toughness += 2
			},
		}},
	})
}
