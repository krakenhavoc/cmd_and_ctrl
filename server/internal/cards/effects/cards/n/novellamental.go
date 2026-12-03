package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Novellamental — Creature — Elemental {1}{U}, 2/1 (Unstable, S82 gap7 f082, #6479):
//
//	"Flying
//	 This creature can block only creatures with flying."
//
// Belbe's Percher's pair: flying, and the block rule is NemBlocksOnlyFlyers
// on this creature, read through the layers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2cb37c66-bba4-4f90-9134-6b738462457e",
		Name:            "Novellamental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		BlockRules:      effects.NemBlocksOnlyFlyers(effects.OnSelf()),
	})
}
