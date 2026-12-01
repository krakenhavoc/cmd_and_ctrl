package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Enormous Baloth — Creature — Beast {6}{G}, 7/7 (Magic 2010, #5585):
//
// A vanilla creature: no rules text, so the spec is its identity.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6189cd17-61aa-420a-ba53-5ddaf2bbc2ba",
		Name:         "Enormous Baloth",
		Completeness: effects.CompletenessFull,
	})
}
