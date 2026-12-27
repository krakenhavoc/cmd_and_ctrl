package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bond of Agony — Sorcery {X}{B} (Dissension, #5598):
//
//	"As an additional cost to cast this spell, pay X life.
//	 Each other player loses X life."
//
// Hatred's PayXLifeCost; "each other player" is every opponent at this
// table (eachOpponentLosesLife).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID: "8e7bd5ae-005a-47d8-90bc-69f48cd8793d",
		Name:     "Bond of Agony",
		// #7193: life loss only, so smart auto-pass doesn't read it as a
		// possible wipe.
		Purpose:        game.Purpose{Answers: game.AnswerValue},
		Completeness:   effects.CompletenessFull,
		XMatters:       true,
		AdditionalCost: effects.PayXLifeCost(),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, p := range ctx.OtherPlayers() {
				if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), p, -ctx.X()); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
