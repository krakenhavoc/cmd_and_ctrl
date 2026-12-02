package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Patriarch's Desire — Enchantment — Aura {3}{B} (Odyssey, S82 gap batch d018,
// #5613):
//
//	"Enchant creature
//	 Enchanted creature gets +2/-2.
//	 Threshold — Enchanted creature gets an additional +2/-2 as long as there are
//	 seven or more cards in your graveyard."
//
// Two layer 7c statics on the enchanted creature; the second is read live
// against the Aura's controller's graveyard (CR 613.4c).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23b518ab-561f-4551-8270-082cde99b993",
		Name:         "Patriarch's Desire",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Static: []game.StaticAbility{
			effects.PumpAttached(2, -2),
			{
				Label:    "Threshold — Enchanted creature gets an additional +2/-2.",
				Layer:    game.Layer7PT,
				SubLayer: game.SubLayer7C_Modify,
				AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
					return effects.AttachedToSource(target, g, source) && effects.FraThresholdMet(g, source.Controller)
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power += 2
					c.Toughness -= 2
				},
			},
		},
	})
}
