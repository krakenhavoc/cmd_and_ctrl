package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Solidarity — Instant {3}{W} (Urza's Destiny, #5621):
//
//	"Creatures you control get +0/+5 until end of turn."
//
// Steadfastness at +0/+5, through the shared
// creaturesYouControlGetUntilEOT body: the creatures you control as it
// resolves are the ones boosted (CR 611.2c), and the boost ends in the
// cleanup step (CR 514.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7b094a2b-2b69-4a9b-9829-c1aabc53f75e",
		Name:         "Solidarity",
		Purpose:      game.Purpose{Answers: game.AnswerPump}, // #4734 slice 6
		Completeness: effects.CompletenessFull,
		OnResolve:    effects.CreaturesYouControlGetUntilEOT(0, 5, "Solidarity — creatures you control get +0/+5"),
	})
}
