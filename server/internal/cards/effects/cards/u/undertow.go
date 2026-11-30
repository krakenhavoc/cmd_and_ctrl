package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Undertow — Enchantment {2}{U} (Legends, S82 OLD batch 879, #5639):
//
//	"Creatures with islandwalk can be blocked as though they didn't have islandwalk."
//
// The block rule of #6195 (BlockableAsThoughNoLandwalk): islandwalk is waived for every
// attacking creature at the table, whoever controls the enchantment. The
// creatures keep the keyword; every other evasion applies as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1dc51112-ee5d-492a-9c79-80ebcad60bc8",
		Name:         "Undertow",
		Completeness: effects.CompletenessFull,
		BlockRules:   []game.BlockRule{effects.BlockableAsThoughNoLandwalk("islandwalk")},
	})
}
