package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Great Wall — Enchantment {2}{W} (Legends, S82 OLD batch 879, #5639):
//
//	"Creatures with plainswalk can be blocked as though they didn't have plainswalk."
//
// The block rule of #6195 (BlockableAsThoughNoLandwalk): plainswalk is waived for every
// attacking creature at the table, whoever controls the enchantment. The
// creatures keep the keyword; every other evasion applies as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "232d7613-4156-4bf5-9746-97fc79e4193d",
		Name:         "Great Wall",
		Completeness: effects.CompletenessFull,
		BlockRules:   []game.BlockRule{effects.BlockableAsThoughNoLandwalk("plainswalk")},
	})
}
