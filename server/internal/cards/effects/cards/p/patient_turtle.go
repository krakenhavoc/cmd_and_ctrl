package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Patient Turtle — Creature — Turtle {2}{G}{G}, 3/3 (Mystery Booster 2 playtest, #6479):
//
//	"Patient Turtle enters with two +1/+1 counters on it if you didn't go first
//	 this game."
//
// A self-entry replacement (CR 614.1c) that reads Game.StartingSeat.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01851796-44f3-47ee-b00b-f65e0ab97493",
		Name:         "Patient Turtle",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldF041EntersWithCountersIfNotFirst(game.CounterPlusOne, 2)},
	})
}
