package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Seek New Knowledge — Instant {1}{U} (Historic Horizons, S82 GAP7 batch
// f104, #6479):
//
//	"Seek two nonland cards, then put a card from your hand on the bottom
//	 of your library."
//
// Two seeks (seek.go, seam S7-03): two different nonland cards of the
// library at random into the hand, fewer when the library holds fewer.
// Then the caster chooses any card of the hand, the sought ones included,
// and tucks it on the bottom (Jace, Multiverse Architect's step). The
// choice waits for the seek's move to settle (CR 608.2c), and an empty
// hand puts nothing on the bottom.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5a335534-f2de-4c9a-8584-1bb9b301034d",
		Name:         "Seek New Knowledge",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2, Answers: game.AnswerValue},
		OnResolve: effects.ResolveSteps(
			effects.Seek{N: 2, Match: effects.SeekNonland},
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.RfPutCardFromHandOnBottom(ctx, "Seek New Knowledge — put a card from your hand on the bottom of your library")
			}),
		),
	})
}
