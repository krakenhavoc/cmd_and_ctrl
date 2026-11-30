package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lance — Enchantment — Aura {W} (Limited Edition Alpha, S82 OLD batch 895, #5642):
//
//	"Enchant creature
//	 Enchanted creature has first strike."
//
// A layer 6 keyword grant that follows the Aura.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5960dd01-6797-4c73-b48a-f637b9c288cc",
		Name:         "Lance",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("first strike")},
	})
}
