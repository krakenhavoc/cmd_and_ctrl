package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cryptic Annelid — Creature — Worm Beast {3}{U}, 1/4 (Future Sight, S82,
// #5594):
//
//	"When this creature enters, scry 1, then scry 2, then scry 3."
//
// Three scry instructions in order, each its own look and arrangement
// (CR 701.22a), so the second sees what the first left on top.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "32ebc862-3bf6-4754-b7b8-8bb73f1651cf",
		Name:         "Cryptic Annelid",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 6},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Cryptic Annelid — scry 1, then scry 2, then scry 3",
				effects.Do(effects.Scry{N: 1}, effects.Scry{N: 2}, effects.Scry{N: 3})),
		},
	})
}
