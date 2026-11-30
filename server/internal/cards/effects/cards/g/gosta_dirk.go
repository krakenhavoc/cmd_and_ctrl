package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gosta Dirk — Legendary Creature (Legends, S82 OLD batch 875, #5639):
//
//	"First strike
//	 Creatures with islandwalk can be blocked as though they didn't have islandwalk."
//
// Quagmire's block rule (#6195, BlockableAsThoughNoLandwalk) on a creature with
// first strike: while it is on the battlefield every attacker at the table loses
// the islandwalk evasion (CR 702.14c), keeping the keyword itself.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fb966147-1d60-4150-b4e7-acf301b2d067",
		Name:            "Gosta Dirk",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		BlockRules:      []game.BlockRule{effects.BlockableAsThoughNoLandwalk("islandwalk")},
	})
}
