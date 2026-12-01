package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Second Thoughts — Instant {4}{W} (Eternal Masters, S82 gap batch c011,
// #5542):
//
//	"Exile target attacking creature.
//	 Draw a card."
//
// The two sentences are two steps (ResolveSteps). The exile needs the target
// to be an attacking creature as the spell is cast and as it resolves (CR
// 608.2b); the draw happens even when the target has gone (it is not
// conditional on the exile, CR 608.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "41bfef9f-6eb7-49c7-9b90-ff9f385ba670",
		Name:         "Second Thoughts",
		Completeness: effects.CompletenessFull,
		Purpose: game.Purpose{
			Answers: game.AnswerRemove,
			Draws:   1,
		},
		Targets: effects.TargetCreature("target attacking creature", effects.B41Attacking()),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error { return effects.ExileTheFirstLegalTarget(ctx.Game, ctx.Item) }),
			effects.DrawCards{N: 1},
		),
	})
}
