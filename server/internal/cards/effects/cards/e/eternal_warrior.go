package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Eternal Warrior — Enchantment — Aura {R} (Legends, S82 OLD batch 870):
//
//	"Enchant creature
//	 Enchanted creature has vigilance."
//
// The shared attachment keyword grant (layer 6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dab28bc6-3b2a-444f-b596-0a8d95d6d28c",
		Name:         "Eternal Warrior",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("vigilance")},
	})
}
