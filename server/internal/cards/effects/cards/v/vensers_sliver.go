package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Venser's Sliver — Artifact Creature — Sliver {5}, 3/3 (Time Spiral, #5596):
// no abilities.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "54d65915-3833-4e4d-a066-37ae9507846f",
		Name:         "Venser's Sliver",
		Completeness: effects.CompletenessFull,
	})
}
