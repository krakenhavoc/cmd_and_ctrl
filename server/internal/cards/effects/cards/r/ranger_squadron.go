package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ranger Squadron — Creature — Cat Ranger {4}{W}{W}, 3/4 (Alchemy Horizons:
// Baldur's Gate; S82 GAP7 batch f190, #6479):
//
//	"Flying, double team (When this creature attacks, conjure a duplicate
//	 into your hand, then both of them perpetually lose double team.)"
//
// Both are engine keywords: flying and double team (S7-15,
// game/double_team.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c43290ec-d390-493d-9754-950a9606bddd",
		Name:            "Ranger Squadron",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", game.KeywordDoubleTeam},
	})
}
