package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Princess Lucrezia — Legendary Creature — Human Wizard {3}{U}{U}{B}, 5/4 (Legends, S82 OLD batch 882, #5639):
//
//	"{T}: Add {U}."
//
// A creature with a tap mana ability and nothing else; it can't be tapped for mana
// while summoning sick (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dd1d21f5-f5cd-43e4-8155-3cca85da80a9",
		Name:         "Princess Lucrezia",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{U}",
			Label:    "Add {U}",
		}},
	})
}
