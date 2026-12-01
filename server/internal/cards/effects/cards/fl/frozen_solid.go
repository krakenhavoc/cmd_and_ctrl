package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Frozen Solid — Enchantment — Aura {1}{U}{U} (Coldsnap, #5597):
//
//	"Enchant creature
//	 Enchanted creature doesn't untap during its controller's untap step.
//	 When enchanted creature is dealt damage, destroy it."
//
// The untap restriction is Bitter Chill's and the destroy trigger is Mortal
// Wound's (DestroyItWhenAttachedCreatureIsDealtDamage): any damage above zero
// dealt to the creature it enchants destroys it, whoever deals it. The
// creature is not tapped by the Aura itself, only kept from untapping.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "7101f0ab-89ce-4b13-a5a8-4cabd6c8670d",
		Name:                  "Frozen Solid",
		Completeness:          effects.CompletenessFull,
		Targets:               effects.EnchantCreature(),
		Purpose:               game.Purpose{Aura: game.AuraHarm},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.EnchantedDoesntUntap()},
		Triggered:             []game.TriggeredAbility{effects.DestroyItWhenAttachedCreatureIsDealtDamage("Frozen Solid — destroy enchanted creature")},
	})
}
