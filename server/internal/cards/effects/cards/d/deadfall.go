package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Deadfall — Enchantment {2}{G} (Legends, S82 OLD batch 879, #5639):
//
//	"Creatures with forestwalk can be blocked as though they didn't have forestwalk."
//
// The block rule of #6195 (BlockableAsThoughNoLandwalk): forestwalk is waived for every
// attacking creature at the table, whoever controls the enchantment. The
// creatures keep the keyword; every other evasion applies as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6a7d6bb7-d6ad-48a4-8923-4083e0c90786",
		Name:         "Deadfall",
		Completeness: effects.CompletenessFull,
		BlockRules:   []game.BlockRule{effects.BlockableAsThoughNoLandwalk("forestwalk")},
	})
}
