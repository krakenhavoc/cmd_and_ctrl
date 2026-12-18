package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Otherworldly Journey — Instant — Arcane {1}{W} (Champions of Kamigawa, S82 OLD
// gap batch d115, #5603):
//
//	"Exile target creature. At the beginning of the next end step, return that
//	 card to the battlefield under its owner's control with a +1/+1 counter on
//	 it."
//
// Long Road Home's resolution (ExileTargetsThenScheduleReturnBody): the exile now,
// the delayed return at the next end step with a +1/+1 counter, as a new object
// under its owner's control (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4a080242-412d-4968-ad57-2667dab977f5",
		Name:         "Otherworldly Journey",
		Purpose:      game.Purpose{RemovesByExile: true, Answers: game.AnswerSurvive | game.AnswerPump | game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ExileTargetsThenScheduleReturnBody(ctx,
				"Otherworldly Journey — return the exiled card with a +1/+1 counter",
				effects.ReturnExiledWithAPlusOneCounterBody)
		},
	})
}
