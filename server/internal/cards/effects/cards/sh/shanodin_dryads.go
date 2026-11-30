package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shanodin Dryads — Creature — Nymph Dryad {G}, 1/1 (Limited Edition Alpha, S82 OLD batch 901, #5642):
//
//	"Forestwalk"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "998484cc-fefc-4da5-9987-5d6e89599c34",
		Name:            "Shanodin Dryads",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"forestwalk"},
	})
}
