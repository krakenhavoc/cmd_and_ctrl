package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Timecrafting — Instant {X}{R} (Planar Chaos, S82, #5595):
//
//	"Choose one —
//	 • Remove X time counters from target permanent or suspended card.
//	 • Put X time counters on target permanent with a time counter on it or
//	 suspended card."
//
// Timebender's two bullets with the announced X for the number.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "57939644-6f9a-4653-920b-f2d28559a9ca",
		Name:         "Timecrafting",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		XMatters:     true,
		Modes: effects.OldD085TimeCounterModes(
			"Remove X time counters from target permanent or suspended card.",
			"Put X time counters on target permanent with a time counter on it or suspended card.",
			func(ctx *effects.Context) int { return ctx.X() }),
	})
}
