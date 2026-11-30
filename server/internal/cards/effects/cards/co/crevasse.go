package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crevasse — Enchantment {2}{R} (Legends, S82 OLD batch 879, #5639):
//
//	"Creatures with mountainwalk can be blocked as though they didn't have mountainwalk."
//
// The block rule of #6195 (BlockableAsThoughNoLandwalk): mountainwalk is waived for every
// attacking creature at the table, whoever controls the enchantment. The
// creatures keep the keyword; every other evasion applies as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6d03297b-fa54-438e-99c8-37f92163aeff",
		Name:         "Crevasse",
		Completeness: effects.CompletenessFull,
		BlockRules:   []game.BlockRule{effects.BlockableAsThoughNoLandwalk("mountainwalk")},
	})
}
