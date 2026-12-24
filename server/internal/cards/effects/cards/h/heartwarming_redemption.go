package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Heartwarming Redemption — Instant {2}{R}{W} (War of the Spark, #5520):
//
//	"Discard all the cards in your hand, then draw that many cards plus one.
//	 You gain life equal to the number of cards in your hand."
//
// The discard and the draw are two steps (CR 608.2c): the hand is emptied,
// N + 1 cards are drawn, and the life gained is the size of the hand as it
// stands after the draw, read when that instruction is carried out (so a
// replaced or short draw counts what actually arrived). With an empty hand
// the spell draws one card and gains 1.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "011af4c1-e8ed-44bf-b7b5-dfdc18524cd0",
		Name:         "Heartwarming Redemption",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{DiscardsHand: true, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			you := ctx.Controller()
			n, err := effects.DiscardWholeHand(ctx.Game, you)
			if err != nil {
				return err
			}
			if err := (effects.DrawCards{Player: you, N: n + 1}).Apply(ctx); err != nil {
				return err
			}
			p := ctx.Game.PlayerByIDForEffect(you)
			if p == nil {
				return nil
			}
			return effects.GainLife{Amount: p.Hand.Size()}.Apply(ctx)
		},
	})
}
