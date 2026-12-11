package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Galewind Moose — Creature — Elemental Elk {4}{G}{G}, 6/6 (Bloomburrow,
// #4467):
//
//	"Flash
//	 Reach, vigilance, trample"
//
// Four printed keywords and nothing else, declared as Ambush Viper
// declares its two: flash lets it be cast any time you could cast an
// instant (CR 702.8a), and reach, vigilance and trample are the engine's
// combat keywords.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b0747a4f-d041-4750-aef5-a5d101696f65",
		Name:            "Galewind Moose",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "reach", "vigilance", "trample"},
	})
}
