package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kaervek's Spite — Instant {B}{B}{B} (Visions, #5631):
//
//	"As an additional cost to cast this spell, sacrifice all permanents
//	 you control and discard your hand.
//	 Target player loses 5 life."
//
// The cost is SacrificeAllPermanentsAndDiscardYourHand
// (discard_cost_forms.go): every permanent the caster controls leaves as
// one sacrifice and every other card in hand is discarded, both with the
// spell on the stack (CR 601.2h), chosen by nobody; an empty board and an
// empty hand pay it (CR 118.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "7d69be1e-701a-4bcb-a83e-38b4174f7828",
		Name:           "Kaervek's Spite",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: effects.SacrificeAllPermanentsAndDiscardYourHand(),
		Targets:        effects.TargetPlayer("target player"),
		Purpose:        game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, LifeLoss: 5})},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetPlayer {
					return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), t.ID, -5)
				}
			}
			return nil
		},
	})
}
