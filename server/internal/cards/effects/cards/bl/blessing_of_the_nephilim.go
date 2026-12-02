package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blessing of the Nephilim — Enchantment — Aura {W} (Dissension, S82 OLD gap
// d070, #5598):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+1 for each of its colors."
//
// PumpAttachedPer over the enchanted creature's colours as the earlier layers
// leave it (CR 105.2, CR 613.1e: colour-changing effects apply before layer 7
// and the count is read when the layer 7c pass runs). Colorless is no colour
// (CR 105.2c), so a colorless creature gets +0/+0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0904cc0e-e2c9-4a85-89c7-4254fd423bf8",
		Name:         "Blessing of the Nephilim",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{effects.PumpAttachedPer(1, 1, func(g *game.Game, source *game.Card) int {
			host := g.AttachedHostOf(source)
			if host == nil {
				return 0
			}
			seen := map[string]bool{}
			for _, col := range host.Colors {
				if col != "" && col != "C" {
					seen[col] = true
				}
			}
			return len(seen)
		})},
	})
}
