package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fatal Attraction — Enchantment — Aura {2}{R} (Future Sight, S82, #5594):
//
//	"Enchant creature
//	 When this Aura enters, it deals 2 damage to enchanted creature.
//	 At the beginning of your upkeep, this Aura deals 4 damage to enchanted
//	 creature."
//
// Two triggers on the Aura, each dealing the damage with the Aura as the
// source (OldD087DamageEnchanted); the upkeep is its controller's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e5d896f0-78ed-4374-bca0-9b1a70cab86c",
		Name:         "Fatal Attraction",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Fatal Attraction — 2 damage to enchanted creature", effects.OldD087DamageEnchanted(2)),
			effects.AtYourUpkeep("Fatal Attraction — 4 damage to enchanted creature", effects.OldD087DamageEnchanted(4)),
		},
	})
}
