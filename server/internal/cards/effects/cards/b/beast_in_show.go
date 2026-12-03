package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Beast in Show — Creature — Beast {4}{G}{G}, 6/4 (Unstable, S82 gap7 f081, #6479):
//
//	"Trample"
//
// Keyword only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4c7f54be-70f6-4fc4-b1e0-e46766c37d01",
		Name:            "Beast in Show",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
	})
}
