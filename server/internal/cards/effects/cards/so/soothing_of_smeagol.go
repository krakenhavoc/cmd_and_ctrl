package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soothing of Sméagol — Instant {1}{U}:
//
//	"Return target nontoken creature to its owner's hand. The Ring
//	 tempts you."
//
// The tempt runs once the creature has reached a hand: a commander may
// stop for its owner's command-zone answer (CR 903.9) and is still on
// the battlefield meanwhile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "35a17b42-9d3f-49ef-8218-2780c5ef5f08",
		Name:         "Soothing of Sméagol",
		Purpose:      game.Purpose{RingTempts: 1, Answers: game.AnswerRemove, RemovesByBounce: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target nontoken creature", effects.Not(effects.IsTokenPredicate())),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			// Keyed (#4253 slice 10a).
			return ctx.Game.BounceCardsToHandKeyedForEffect(effects.LegalTargetIDs(ctx), ctx.ItemTail(effects.RingTemptsYouTail))
		},
	})
}
