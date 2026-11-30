package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wanderlust — Enchantment — Aura {2}{G} (Limited Edition Alpha, S82 OLD batch 896, #5642):
//
//	"Enchant creature
//	 At the beginning of the upkeep of enchanted creature's controller, this Aura deals 1 damage to
//	 that player."
//
// The upkeep is that of whoever controls the creature now, so the Aura follows a stolen creature;
// it deals the damage itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "73bddfdb-d1fb-4038-b676-201f6b82beb0",
		Name:         "Wanderlust",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered:    []game.TriggeredAbility{effects.S82OldB896UpkeepDamageToEnchantedCreaturesController("Wanderlust")},
	})
}
