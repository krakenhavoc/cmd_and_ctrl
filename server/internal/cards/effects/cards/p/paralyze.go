package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Paralyze — Enchantment — Aura {B} (Limited Edition Alpha, S82 OLD b897, #5642):
//
//	"Enchant creature
//	 When this Aura enters, tap enchanted creature.
//	 Enchanted creature doesn't untap during its controller's untap step.
//	 At the beginning of the upkeep of enchanted creature's controller, that
//	 player may pay {4}. If the player does, untap the creature."
//
// Bitter Chill's tap and untap lock plus Dance of the Dead's upkeep payment.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "e9b4e857-39e5-4a06-89ad-3dd94b3f252a",
		Name:                  "Paralyze",
		Completeness:          effects.CompletenessFull,
		Targets:               effects.EnchantCreature(),
		Purpose:               game.Purpose{Aura: game.AuraHarm},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.EnchantedDoesntUntap()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Paralyze — tap enchanted creature", effects.TapEnchantedCreatureOnEntry),
			effects.On(game.EventBeginUpkeep, effects.UpkeepOfEnchantedCreaturesController,
				"Paralyze — that player may pay {4}; if they do, untap the creature",
				effects.MayPayToUntapEnchantedCreature("Paralyze", "{4}")),
		},
	})
}
