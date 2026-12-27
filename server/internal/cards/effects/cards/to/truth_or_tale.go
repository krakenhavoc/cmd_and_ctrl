package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Truth or Tale — Instant {1}{U} (Time Spiral, #5596):
//
//	"Reveal the top five cards of your library and separate them into two
//	 piles. An opponent chooses one of those piles. Put a card from the
//	 chosen pile into your hand, then put all other cards revealed this way
//	 on the bottom of your library in any order."
//
// Intrude on the Mind's split (the caster separates, one opponent chooses),
// then the caster picks one card of the chosen pile for their hand and the
// unpicked cards of both piles go to the bottom as one ordering
// (s82_old_d101_helpers.go). An empty chosen pile (CR 700.3d) puts nothing
// into the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "10674c2f-7920-4505-b8d5-e96f3da1cda3",
		Name:         "Truth or Tale",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			revealed := ctx.Game.RevealTopOfLibraryForEffect(ctx.Controller(), ctx.Source(), 5,
				"Truth or Tale — reveal the top five cards of your library")
			if len(revealed) == 0 {
				return nil
			}
			return effects.ChoosePlayer{
				Among:    effects.Opponents,
				Question: "Truth or Tale — choose an opponent to choose one of the two piles",
				Decides:  true,
				ThenKey:  effects.S82OldD101TruthOrTaleChooser,
				Carry:    revealed,
			}.Apply(ctx)
		},
	})
}
