package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Riven Turnbull — Legendary Creature — Human Advisor {5}{U}{B}, 5/7 (Legends, S82 OLD batch 882, #5639):
//
//	"{T}: Add {B}."
//
// A creature with a tap mana ability and nothing else; it can't be tapped for mana
// while summoning sick (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2742d506-897f-4d30-ba43-ce0374984849",
		Name:         "Riven Turnbull",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{B}",
			Label:    "Add {B}",
		}},
	})
}
