package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Uthden Troll — Creature — Troll {2}{R}, 2/2 (Limited Edition Alpha, S82 OLD b899, #5642):
//
//	"{R}: Regenerate this creature."
//
// The shared regeneration row (CR 701.19).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d6329dcc-b450-482a-8ee3-45449f7a4b3d",
		Name:         "Uthden Troll",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.RegenerateThisRow("{R}")},
	})
}
