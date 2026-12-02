package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wandering Ones — Creature — Spirit {U}, 1/1 (Champions of Kamigawa, S82 OLD
// gap batch d121, #5603):
//
// A vanilla creature: no rules text, so the spec is its identity.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1bbddbd2-9c85-4a1d-87aa-0c2eb2e0fb73",
		Name:         "Wandering Ones",
		Completeness: effects.CompletenessFull,
	})
}
