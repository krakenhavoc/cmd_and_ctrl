package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Clay Statue — Artifact Creature — Golem {4}, 3/1 (Antiquities, S82 OLD batch 884, #5640):
//
//	"{2}: Regenerate this creature."
//
// The regenerate row (RegenerateThisRow) at {2}: one shield on the Statue the next
// time it would be destroyed this turn (CR 701.19a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cc1ba59c-bb70-4da9-bbd0-a466075f9053",
		Name:         "Clay Statue",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.RegenerateThisRow("{2}")},
	})
}
