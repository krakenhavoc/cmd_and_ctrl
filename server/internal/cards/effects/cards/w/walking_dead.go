package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Walking Dead — Creature — Zombie {1}{B}, 1/1 (Legends, S82 OLD b865, #5639):
//
//	"{B}: Regenerate this creature."
//
// Ancient Silverback's row (RegenerateThisRow): one shield per activation
// (CR 701.19a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5791456c-7b3c-4e93-a6d1-94ab01858816",
		Name:         "Walking Dead",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.RegenerateThisRow("{B}")},
	})
}
