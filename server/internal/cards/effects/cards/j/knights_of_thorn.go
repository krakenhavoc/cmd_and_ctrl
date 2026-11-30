package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Knights of Thorn — Creature — Human Knight {3}{W}, 2/2 (The Dark, S82 OLD
// b862, #5638):
//
//	"Protection from red; banding"
//
// Printed keywords: protection from a colour (CR 702.16) and banding
// (ADR 0224).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6d8e1a97-67bf-4260-888c-c10c498b98d8",
		Name:            "Knights of Thorn",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from red", game.KeywordBanding},
	})
}
