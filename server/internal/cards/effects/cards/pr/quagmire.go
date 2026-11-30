package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quagmire — Enchantment {2}{B} (Legends, S82 OLD batch 879, #5639):
//
//	"Creatures with swampwalk can be blocked as though they didn't have swampwalk."
//
// The block rule of #6195 (BlockableAsThoughNoLandwalk): swampwalk is waived for every
// attacking creature at the table, whoever controls the enchantment. The
// creatures keep the keyword; every other evasion applies as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0fb54ed7-4c64-4029-b52d-2bf5343e7426",
		Name:         "Quagmire",
		Completeness: effects.CompletenessFull,
		BlockRules:   []game.BlockRule{effects.BlockableAsThoughNoLandwalk("swampwalk")},
	})
}
