package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Drake with Set's Mechanic — Creature — Drake {2}{U}, 2/2 (Unknown Event,
// S82 gap7 f056, #6479):
//
//	"Flying
//	 Poison Tolerance +2 (It takes two additional poison counters for you to
//	 lose the game to poison.)"
//
// Poison Tolerance is Spec.PoisonTolerance (game/poison_tolerance.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1f471a5a-85c7-4542-b6df-c5c3c0bf4dc8",
		Name:            "Drake with Set's Mechanic",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		PoisonTolerance: 2,
	})
}
