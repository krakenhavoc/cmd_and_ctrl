package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Will-o'-the-Wisp — Creature — Spirit {B}, 0/1 (Limited Edition Alpha, S82 OLD b899, #5642):
//
//	"Flying
//	 {B}: Regenerate this creature."
//
// Printed flying and the shared regeneration row (CR 701.19).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8b60fcfe-fb90-4a00-a708-25b59bfc9b5a",
		Name:            "Will-o'-the-Wisp",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{effects.RegenerateThisRow("{B}")},
	})
}
