package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unnatural Summons — Sorcery {1}{G}{U} (Alchemy: Duskmourn, S82 GAP7 f094,
// #6479):
//
//	"If you weren't the starting player, this spell costs {1} less to cast.
//	 Manifest dread.
//	 Rebound"
//
// The discount is a self cost modifier read off game.StartingSeat; manifest
// dread and rebound are the engine's (CR 701.62, 702.88): cast from hand,
// the spell is exiled as it resolves and cast again for free at the next
// upkeep, manifesting dread again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "831954c6-a16d-47bc-80f8-831003521095",
		Name:              "Unnatural Summons",
		Purpose:           game.Purpose{FaceDown: 1},
		Completeness:      effects.CompletenessFull,
		PrintedKeywords:   []string{game.KeywordRebound},
		SelfCostModifiers: []game.CostModifier{effects.OldF094NotStartingPlayerCost()},
		OnResolve:         func(_ *game.StackItem, ctx *effects.Context) error { return effects.ManifestDread{}.Apply(ctx) },
	})
}
