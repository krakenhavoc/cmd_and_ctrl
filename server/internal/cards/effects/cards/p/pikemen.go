package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pikemen — Creature — Human Soldier {1}{W}, 1/1 (The Dark, S82 OLD b862,
// #5638):
//
//	"First strike; banding"
//
// Kjeldoran Phalanx's keywords: banding is the engine's (game/banding.go,
// ADR 0224).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5556a897-8947-4b78-81ce-a829508a4f11",
		Name:            "Pikemen",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", game.KeywordBanding},
	})
}
