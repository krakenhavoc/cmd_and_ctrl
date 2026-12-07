package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Clam-I-Am — {2}{U} Creature — Clamfolk 2/2 (Unglued, S82 gap8 batch g013,
// seam S8-04):
//
//	"If you roll a 3 on a six-sided die, you may reroll that die."
//
// A reroll in the dice roll's modify window (game/dice_modifiers.go, CR
// 706.2a, 706.2b): offered on each six-sided die its controller rolls whose
// result is 3, as often as a 3 shows. The planar die has no number (CR
// 706.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cd60e1c7-7fb0-4331-ad59-1fa4a0ebb786",
		Name:         "Clam-I-Am",
		Completeness: effects.CompletenessFull,
		DiceModifiers: []game.DiceModifier{{
			Label: "Clam-I-Am", Reroll: true, Sides: 6, Result: 3,
		}},
	})
}
