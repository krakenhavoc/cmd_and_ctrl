package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Squirrel-Powered Scheme — Enchantment {2}{B} (Unfinity, S82 gap7 f028):
//
//	"Increase the result of each die you roll by 2."
//
// A replacement on every roll its controller makes (CR 614.1a): two is added
// to the instruction's modifier, so each die keeps its natural result (a
// "natural 20" still reads the face) and the sum is what a card's table, a
// "5 or higher" trigger or "equal to the result" reads (CR 706.2). Two of
// them add four. The planar die has no numerical result and is left alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "07e7bcff-f95b-4b02-9827-86ee319be5b8",
		Name:         "Squirrel-Powered Scheme",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.IncreaseEachDieYouRollBy("Squirrel-Powered Scheme", 2)},
	})
}
