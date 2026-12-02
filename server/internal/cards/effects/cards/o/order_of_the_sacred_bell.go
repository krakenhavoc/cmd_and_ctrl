package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Order of the Sacred Bell — Creature — Human Monk {3}{G}, 4/3 (Champions of
// Kamigawa, S82 OLD gap batch d115, #5603):
//
// A vanilla creature: no rules text, so the spec is its identity.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0e3099ca-ac2b-4163-bef7-e62a84567744",
		Name:         "Order of the Sacred Bell",
		Completeness: effects.CompletenessFull,
	})
}
