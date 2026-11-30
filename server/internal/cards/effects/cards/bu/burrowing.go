package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Burrowing — Enchantment — Aura {R} (Limited Edition Alpha, S82 OLD b897, #5642):
//
//	"Enchant creature
//	 Enchanted creature has mountainwalk."
//
// Volcanic Strength's grant without the pump.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d6b9b88b-e31b-4b88-9d53-3df5687804ba",
		Name:         "Burrowing",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("mountainwalk")},
	})
}
