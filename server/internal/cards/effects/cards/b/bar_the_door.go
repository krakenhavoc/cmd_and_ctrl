package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bar the Door — Instant {2}{W} (Dark Ascension, #5571):
//
//	"Creatures you control get +0/+4 until end of turn."
//
// Steadfastness's team pump with +0/+4: the creatures you control as it
// resolves get it (CR 611.2c); one that arrives later does not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1ecd7248-ff28-4e12-b72a-0cb279ec7561",
		Name:         "Bar the Door",
		Purpose:      game.Purpose{Answers: game.AnswerPump}, // #4734 slice 6
		Completeness: effects.CompletenessFull,
		OnResolve:    effects.CreaturesYouControlGetUntilEOT(0, 4, "Bar the Door — creatures you control get +0/+4"),
	})
}
