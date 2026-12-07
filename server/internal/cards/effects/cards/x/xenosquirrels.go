package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Xenosquirrels — {1}{B} Creature — Alien Squirrel 0/0 (Unfinity, S82 gap8
// batch g014, seam S8-04):
//
//	"This creature enters with two +1/+1 counters on it.
//	 After you roll a die, you may remove a +1/+1 counter from this creature.
//	 If you do, increase or decrease the result by 1."
//
// The second is an increase or decrease in the dice roll's modify window
// (game/dice_modifiers.go, CR 706.2a, 706.2b), paid by removing a +1/+1
// counter, as many times as it has counters. The planar die has no number
// (CR 706.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d5c54df9-437e-46e1-94cf-91d9f1d343b6",
		Name:         "Xenosquirrels",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(game.CounterPlusOne, 2, "Xenosquirrels: enters with two +1/+1 counters on it"),
		},
		DiceModifiers: []game.DiceModifier{{
			Label: "Xenosquirrels", Amount: 1, OrDecrease: true, RemoveCounter: game.CounterPlusOne,
		}},
	})
}
