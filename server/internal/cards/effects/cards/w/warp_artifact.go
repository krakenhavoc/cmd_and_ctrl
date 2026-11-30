package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Warp Artifact — Enchantment — Aura {B}{B} (Limited Edition Alpha, S82 OLD b897, #5642):
//
//	"Enchant artifact
//	 At the beginning of the upkeep of enchanted artifact's controller, this
//	 Aura deals 1 damage to that player."
//
// Soul Bleed's upkeep trigger, dealing damage instead of draining.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f4b18451-1f40-48bd-8ca9-eec784ad5dd7",
		Name:         "Warp Artifact",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.Artifact()),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, effects.UpkeepOfEnchantedCreaturesController,
				"Warp Artifact — 1 damage to that player", effects.EnchantedPermanentsControllerTakesDamage(1)),
		},
	})
}
