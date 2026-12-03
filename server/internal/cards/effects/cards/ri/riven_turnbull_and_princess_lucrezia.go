package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Riven Turnbull and Princess Lucrezia — Legendary Creature — Human Advisor
// Wizard {5}{U}{B}, 10/11 (Unknown Event, S82 gap7 f068, #6479):
//
//	"{T}: Add {U}{B}."
//
// A mana ability (CR 605.1a) that adds one blue and one black mana.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c7bcf425-1922-4270-b87e-adaf7c2023d7",
		Name:         "Riven Turnbull and Princess Lucrezia",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{U}{B}",
			Label:    "{T}: Add {U}{B}",
		}},
	})
}
