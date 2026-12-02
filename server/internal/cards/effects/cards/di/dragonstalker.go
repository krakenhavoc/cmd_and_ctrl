package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dragonstalker — Creature — Bird Soldier {4}{W}, 3/3 (Scourge, S82 older-set
// gap d027, #5608):
//
//	"Flying, protection from Dragons"
//
// Baneslayer Angel's protection from a creature type, with flying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d9410a82-1b7f-4f3a-a0fd-53099d7594ec",
		Name:            "Dragonstalker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "protection from Dragons"},
	})
}
