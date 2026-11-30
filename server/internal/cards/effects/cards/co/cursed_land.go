package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cursed Land — Enchantment — Aura {2}{B}{B} (Limited Edition Alpha, S82 OLD batch 895, #5642):
//
//	"Enchant land
//	 At the beginning of the upkeep of enchanted land's controller, this Aura deals 1 damage to that
//	 player."
//
// The upkeep is that of whoever controls the land now, so the Aura follows a stolen land; it deals
// the damage itself, from the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0d61239f-28e4-4adb-8f6e-b56e9c8699af",
		Name:         "Cursed Land",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered:    []game.TriggeredAbility{effects.S82OldB895EnchantedControllerUpkeepDamage("Cursed Land", 1)},
	})
}
