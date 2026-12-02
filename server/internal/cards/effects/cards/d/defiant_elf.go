package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Defiant Elf — Creature — Elf {G}, 1/1 (Legions, S82 gap batch d032, #5609):
//
//	"Trample"
//
// A creature with a printed keyword and nothing else.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6faa29c4-582a-42d5-b80c-4dc0bd738493",
		Name:            "Defiant Elf",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
	})
}
