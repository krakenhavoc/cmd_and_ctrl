package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Brambles — Creature — Plant Wall {2}{G}, 2/3 (Limited Edition Alpha, S82 OLD b899, #5642):
//
//	"Defender
//	 {G}: Regenerate this creature."
//
// Printed defender and the shared regeneration row (CR 701.19).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f8d82a00-c10e-4b9e-9642-d05706900a97",
		Name:            "Wall of Brambles",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Activated:       []effects.ActivatedAbility{effects.RegenerateThisRow("{G}")},
	})
}
