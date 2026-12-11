package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Undersimplify — Instant {1}{U} (Alchemy: Baldur's Gate, S82 GAP7 f114,
// #6479):
//
//	"Choose target spell. If it's a creature spell, it perpetually gets
//	 -2/-0. Counter that spell unless its controller pays {2}."
//
// The -2/-0 is a perpetual change to the spell's card (S7-04,
// game/perpetual.go), made before the payment is asked for, so it stays
// whether the spell resolves or is countered. A spell's stack ID is its
// card's instance ID. The soft counter is Miscalculation's
// (CounterUnlessPaid). A target that has left the stack is a fizzle (CR
// 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82ed1bd6-b56d-48e9-932e-78b29c030d63",
		Name:         "Undersimplify",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok {
				return nil
			}
			if c, ok := ctx.Game.LookupCardForEffect(t.ID); ok && c.IsCreature() {
				if err := effects.PerpetuallyModifyCard(ctx, t.ID, game.ModifyPTMod(-2, 0)); err != nil {
					return err
				}
			}
			return effects.CounterUnlessPaid{
				StackID:  t.ID,
				Cost:     "{2}",
				Question: "Undersimplify — pay {2} or your spell is countered",
			}.Apply(ctx)
		},
	})
}
