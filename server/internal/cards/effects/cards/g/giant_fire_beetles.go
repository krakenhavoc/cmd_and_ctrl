package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Giant Fire Beetles — Creature — Insect {2}{R}, 2/2 (Alchemy Horizons:
// Baldur's Gate; S82 GAP7 batch f190, #6479):
//
//	"Menace, double team (When this creature attacks, conjure a duplicate
//	 into your hand, then both of them perpetually lose double team.)"
//
// Both are engine keywords: menace (CR 702.111) and double team (S7-15,
// game/double_team.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a1f1cadd-6fdb-4cce-8ad5-7ed58d098607",
		Name:            "Giant Fire Beetles",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace", game.KeywordDoubleTeam},
	})
}
