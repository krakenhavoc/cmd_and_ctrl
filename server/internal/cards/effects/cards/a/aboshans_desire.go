package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aboshan's Desire — Enchantment — Aura {U} (Odyssey, S82 gap batch d009, #5613):
//
//	"Enchant creature
//	 Enchanted creature has flying.
//	 Threshold — Enchanted creature has shroud as long as there are seven or
//	 more cards in your graveyard."
//
// Flying is the plain grant. Shroud is a second layer-6 grant gated on the
// Aura's controller's graveyard, read live on every recompute.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "95db05eb-2c25-43f2-8e18-dfc64f490634",
		Name:         "Aboshan's Desire",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			effects.GrantToAttached("flying"),
			effects.GrantToAttachedWhile(func(_ *game.Card, g *game.Game, source *game.Card) bool {
				return source != nil && effects.FraThresholdMet(g, source.Controller)
			}, "shroud"),
		},
	})
}
