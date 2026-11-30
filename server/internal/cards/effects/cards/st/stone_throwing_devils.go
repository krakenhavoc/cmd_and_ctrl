package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stone-Throwing Devils — Creature — Devil {B}, 1/1 (Arabian Nights, S82 OLD
// batch 892, #5641):
//
//	"First strike"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "124c8663-21f3-4cd8-a060-9d04be35c43f",
		Name:            "Stone-Throwing Devils",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
	})
}
