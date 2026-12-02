package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Warrior's Honor — Instant {2}{W} (Visions, #5631):
//
//	"Creatures you control get +1/+1 until end of turn."
//
// The creatures you control as it resolves (CR 611.2c), so one that
// enters later this turn is not pumped. A layer 7c change (CR 613.4c)
// that ends at cleanup (CR 514.2).
//
// The shared body is creaturesYouControlGetUntilEOT (#5630).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3c9da49-ef4f-48c7-99c8-0f226b485285",
		Name:         "Warrior's Honor",
		Purpose:      game.Purpose{Answers: game.AnswerPump}, // #4734 slice 6
		Completeness: effects.CompletenessFull,
		OnResolve:    effects.CreaturesYouControlGetUntilEOT(1, 1, "Warrior's Honor — creatures you control get +1/+1"),
	})
}
