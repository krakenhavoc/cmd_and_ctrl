package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gaseous Form — Enchantment — Aura {2}{U} (Eternal Masters, S82 OLD, #5542):
//
//	"Enchant creature
//	 Prevent all combat damage that would be dealt to and dealt by enchanted
//	 creature."
//
// Candletrap's CR 615.1a prevention of combat damage dealt by the host, widened
// to the same damage dealt to it: one replacement that matches a combat damage
// event whose source or recipient is the creature this Aura is attached to,
// read as the damage would be dealt. Noncombat damage is untouched.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "896af9a9-12a2-4dd6-957c-e52150b5f3a2",
		Name:         "Gaseous Form",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Replacements: []game.ReplacementEffect{
			effects.PreventCombatDamageToAndByEnchanted("Gaseous Form — prevent all combat damage dealt to and dealt by enchanted creature"),
		},
	})
}
