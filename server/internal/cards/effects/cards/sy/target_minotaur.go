package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Target Minotaur — Creature — Minotaur Warrior {1}{R}, 2/1 (Unstable, S82
// gap7 f082, #6479):
//
//	"Prowess (Whenever you cast a noncreature spell, this creature gets
//	 +1/+1 until end of turn.)"
//
// Keyword only; prowess is the engine's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a37624f9-8763-444b-95f2-f3a8dc63152b",
		Name:            "Target Minotaur",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"prowess"},
	})
}
