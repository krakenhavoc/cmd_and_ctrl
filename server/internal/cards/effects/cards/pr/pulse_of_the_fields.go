package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pulse of the Fields — Instant {1}{W}{W} (Darksteel, S82 OLD gap batch d066,
// #5605):
//
//	"You gain 4 life. Then if an opponent has more life than you, return Pulse
//	 of the Fields to its owner's hand."
//
// The gain first, then the comparison against every opponent still in the game
// (OldD066AnOpponentHasMoreLife), and the spell goes to its owner's hand as its
// resolution ends (OldD066ReturnSpellToHand).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fc401c08-514d-43ea-9f57-6c3afe7c2652",
		Name:         "Pulse of the Fields",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.GainLife{Player: ctx.Controller(), Amount: 4}).Apply(ctx); err != nil {
				return err
			}
			if effects.OldD066AnOpponentHasMoreLife(ctx.Game, ctx.Controller()) {
				effects.OldD066ReturnSpellToHand(ctx.Game, ctx.Source())
			}
			return nil
		},
	})
}
