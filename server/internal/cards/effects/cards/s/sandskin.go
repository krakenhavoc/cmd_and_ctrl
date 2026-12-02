package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sandskin — Enchantment — Aura {2}{W} (Onslaught, S82, #5610):
//
//	"Enchant creature
//	 Prevent all combat damage that would be dealt to and dealt by enchanted
//	 creature."
//
// Gaseous Form's prevention (CR 615.1a), the shared
// PreventCombatDamageToAndByEnchanted.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "13628636-7fc1-426e-abac-07fc35caf81b",
		Name:         "Sandskin",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Replacements: []game.ReplacementEffect{
			effects.PreventCombatDamageToAndByEnchanted("Sandskin — prevent all combat damage dealt to and dealt by enchanted creature"),
		},
	})
}
