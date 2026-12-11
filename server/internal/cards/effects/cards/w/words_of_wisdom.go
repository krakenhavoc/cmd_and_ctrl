package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Words of Wisdom — Instant {1}{U} (Odyssey, #5613):
//
//	"You draw two cards, then each other player draws a card."
//
// The caster draws two, then every other player still in the game draws one, in
// seat order from the caster.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cff1b9bb-2a4c-4522-94a4-a674f942e376",
		Name:         "Words of Wisdom",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2, Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.DrawCards{Player: item.Controller, N: 2}).Apply(ctx); err != nil {
				return err
			}
			for _, p := range ctx.Game.Seats {
				if p == nil || p.Eliminated || p.ID == item.Controller {
					continue
				}
				if err := (effects.DrawCards{Player: p.ID, N: 1}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
