package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phyrexian Harvester — Creature — Phyrexian Horror {R}{R}{R}{R}, 5/5
// (Alchemy: Phyrexia: All Will Be One, S82 GAP7 batch f110, #6479):
//
//	"Menace
//	 Whenever Phyrexian Harvester is dealt damage, seek that many nonland
//	 cards. At the beginning of your next end step, discard those cards."
//
// All the damage dealt at once is one batch (CR 603.2c), so "that many" is
// the batch's total. The sought cards go to the hand together; a delayed
// trigger keeps each with its CR 400.7 epoch and, at the controller's next
// end step, discards those still in the hand as the same objects.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2ff37e61-52b2-4886-8dfe-db6b23d9b0be",
		Name:            "Phyrexian Harvester",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Purpose:         game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.S82F110PhyrexianHarvesterDamaged("Phyrexian Harvester — seek that many nonland cards; discard them at your next end step"),
		},
	})
}
