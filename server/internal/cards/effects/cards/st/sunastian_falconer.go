package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sunastian Falconer — Legendary Creature — Human Shaman {3}{R}{G}, 4/4 (Legends, S82 OLD batch 882, #5639):
//
//	"{T}: Add {C}{C}."
//
// A creature with a tap mana ability and nothing else; it can't be tapped for mana
// while summoning sick (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3d6314b5-3ace-4793-9549-7b17db2a735d",
		Name:         "Sunastian Falconer",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}{C}",
			Label:    "Add {C}{C}",
		}},
	})
}
