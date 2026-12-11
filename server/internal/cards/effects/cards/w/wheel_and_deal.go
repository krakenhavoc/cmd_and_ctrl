package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wheel and Deal — Instant {3}{U} (Secret Lair Drop, S82 older-set gap c005, #5462):
//
//	"Any number of target opponents each discard their hands, then draw seven
//	 cards.
//	 Draw a card."
//
// Zero targets is legal (the spell then only draws). Every chosen opponent still
// a legal target discards their whole hand before any of them draws, then each
// draws seven, then the caster draws a card (Whispering Madness's order).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7c6f07c-3cc3-4271-bbc7-9f7d5bbed3e8",
		Name:         "Wheel and Deal",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerValue},
		Targets:      effects.TargetPlayer("any number of target opponents", effects.Opponent()).WithCount(0, 0),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var victims []game.TargetRef
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetPlayer {
					victims = append(victims, t)
				}
			}
			for _, t := range victims {
				if _, err := effects.DiscardWholeHand(ctx.Game, t.ID); err != nil {
					return err
				}
			}
			for _, t := range victims {
				if err := (effects.DrawCards{Player: t.ID, N: 7}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
}
