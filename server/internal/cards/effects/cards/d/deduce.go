package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deduce — Instant {1}{U} (Secrets of Strixhaven Commander, #4834):
//
//	"Draw a card. Investigate. (Create a Clue token. It's an artifact
//	 with "{2}, Sacrifice this token: Draw a card.")"
//
// Each sentence waits for the prompt the one before it asks (CR
// 608.2c, #4155), so a replacement choice on the draw settles before the
// Clue is made.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eeae4161-9f35-45df-8b3c-c55e37f49cd1",
		Name:         "Deduce",
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerValue},
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(
			effects.DrawCards{N: 1},
			effects.Investigate{N: 1},
		),
	})
}
