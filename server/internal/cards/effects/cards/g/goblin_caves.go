package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Caves — Enchantment — Aura {1}{R}{R} (The Dark, S82 OLD b860, #5638):
//
//	"Enchant land
//	 As long as enchanted land is a basic Mountain, Goblin creatures get +0/+2."
//
// A layer 7c modify over every Goblin creature, yours or not, rechecked as the layers are recomputed
// (CR 613.4c): it applies only while the land is a basic land with the Mountain subtype, so a land
// turned into another type, or one that loses basic, switches it off.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3ab5c3a7-12e7-4394-a495-0bc7c310bf9c",
		Name:         "Goblin Caves",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			effects.OldB860GoblinsGetWhileEnchantingABasicMountain(0, 2, "As long as enchanted land is a basic Mountain, Goblin creatures get +0/+2."),
		},
	})
}
