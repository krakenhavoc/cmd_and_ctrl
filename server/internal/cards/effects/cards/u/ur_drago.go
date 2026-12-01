package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ur-Drago — Legendary Creature (Legends, S82 OLD batch 875, #5639):
//
//	"First strike
//	 Creatures with swampwalk can be blocked as though they didn't have swampwalk."
//
// Quagmire's block rule (#6195, BlockableAsThoughNoLandwalk) on a creature with
// first strike: while it is on the battlefield every attacker at the table loses
// the swampwalk evasion (CR 702.14c), keeping the keyword itself.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "537162d5-a2c2-4ad4-9fae-d2ec7a269dcc",
		Name:            "Ur-Drago",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		BlockRules:      []game.BlockRule{effects.BlockableAsThoughNoLandwalk("swampwalk")},
	})
}
