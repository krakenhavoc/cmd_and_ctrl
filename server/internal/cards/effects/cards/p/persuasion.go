package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Persuasion — Enchantment — Aura {3}{U}{U} (Odyssey, S82 gap batch d018,
// #5613):
//
//	"Enchant creature
//	 You control enchanted creature."
//
// Control Magic's control change (layer 2, CR 613.1b), for the Aura's controller.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a503d302-6b12-4d82-9ba6-73efbcb1b1a2",
		Name:         "Persuasion",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Static:       []game.StaticAbility{effects.ControlAttachedBySource()},
	})
}
