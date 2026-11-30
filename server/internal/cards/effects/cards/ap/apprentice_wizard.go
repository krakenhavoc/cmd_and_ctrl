package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Apprentice Wizard — Creature — Human Wizard {1}{U}{U}, 0/1 (The Dark, S82
// OLD b863, #5638):
//
//	"{U}, {T}: Add {C}{C}{C}."
//
// A mana ability (CR 605.1a) with a mana and the {T} in its cost, producing
// three colorless mana (Basalt Monolith's {C}{C}{C}). It needs no target, so
// it resolves immediately; the creature must have been under its controller's
// control since the turn began to pay the {T}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d16d2451-1c21-4a6b-8a4a-40ac8cd9fe08",
		Name:         "Apprentice Wizard",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Mana: "{U}", Tap: true},
			Produced: "{C}{C}{C}",
			Label:    "{U}, {T}: Add {C}{C}{C}.",
		}},
	})
}
