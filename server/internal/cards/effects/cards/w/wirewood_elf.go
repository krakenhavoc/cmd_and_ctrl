package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wirewood Elf — Creature — Elf Druid {1}{G}, 1/2 (Onslaught, #5610):
//
//	"{T}: Add {G}."
//
// The plain green tap mana ability of Llanowar Elves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4aab6794-506f-413c-91e0-d886e0019dce",
		Name:         "Wirewood Elf",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{G}",
			Label:    "Add {G}",
		}},
	})
}
