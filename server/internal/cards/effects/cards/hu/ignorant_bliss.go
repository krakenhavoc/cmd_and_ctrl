package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ignorant Bliss — Instant {1}{R} (Dissension, S82 OLD gap d071, #5598):
//
//	"Exile all cards from your hand face down. At the beginning of the next end
//	 step, return those cards to your hand, then draw a card."
//
// Suppress's shape: the hand is exiled face down as one event (Memory Jar's
// ExileHandFaceDownKeyedForEffect, which runs its tail even for an empty hand),
// then a delayed trigger at the next end step returns the cards that are still
// the same objects in exile (CR 400.7), and then its controller draws a card,
// whether or not any card came back.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9cf12838-64fe-49c9-9181-e0f6118c0bf6",
		Name:         "Ignorant Bliss",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect, Draws: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.ExileHandFaceDownKeyedForEffect(ctx.Controller(), ctx.ItemTail(ignorantBlissSchedule))
		},
	})
}

var ignorantBlissSchedule = effects.CardTail("s82-old-d071/ignorant-bliss-schedule", func(ctx *effects.Context, o game.TailOutcome) error {
	var objs []game.ObjectRef
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
			objs = append(objs, game.ObjectRef{ID: id, Epoch: ctx.Game.ObjectEpochForEffect(id)})
		}
	}
	return effects.ScheduleDelayedTrigger{
		At:     game.StepEnd,
		Label:  "Ignorant Bliss — return the exiled cards to your hand, then draw a card",
		Body:   ignorantBlissReturn,
		Params: game.EffectParams{Objects: objs},
	}.Apply(ctx)
})

var ignorantBlissReturn = game.DelayedBody("s82-old-d071/ignorant-bliss-return", func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
	var back []uuid.UUID
	for _, ref := range item.Params.Objects {
		z := g.FindCardZoneForEffect(ref.ID)
		if z != nil && z.Kind == game.ZoneExile && g.ObjectEpochForEffect(ref.ID) == ref.Epoch {
			back = append(back, ref.ID)
		}
	}
	if len(back) > 0 {
		g.BounceCardsToHandForEffect(back)
	}
	return g.DrawNForEffect(item.Controller, 1)
})
