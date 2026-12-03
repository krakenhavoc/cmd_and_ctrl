package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soldiers of the Watch — Creature — Human Soldier {1}{W}, 2/1 (Alchemy
// Horizons: Baldur's Gate; S82 GAP7 batch f190, #6479):
//
//	"Double team (When this creature attacks, conjure a duplicate into your
//	 hand, then both of them perpetually lose double team.)"
//
// Double team is the engine keyword (S7-15, game/double_team.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "84d5269b-6d5d-4d0d-bd12-207f359fe48c",
		Name:            "Soldiers of the Watch",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
	})
}
