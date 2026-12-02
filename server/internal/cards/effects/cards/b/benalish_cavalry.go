package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Benalish Cavalry — Creature — Human Knight {1}{W}, 2/2 (Time Spiral, S82
// OLD gap batch d093, #5596):
//
//	"Flanking"
//
// The engine's printed-keyword flanking trigger (flanking.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0bf619f9-4b19-404c-995f-f23a4b859dd4",
		Name:            "Benalish Cavalry",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flanking"},
	})
}
