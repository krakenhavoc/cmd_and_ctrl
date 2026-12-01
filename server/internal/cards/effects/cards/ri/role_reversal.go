package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Role Reversal — {U}{U}{R} Sorcery (War of the Spark, S82 seam
// shared-type-target-pair, #5458, #5520):
//
//	"Exchange control of two target permanents that share a permanent type."
//
// Shifting Loyalties' exchange over two clauses whose second pick is related
// to the first by a permanent type rather than a card type
// (SharesAPermanentTypeWithTarget): the two must have one of the six
// permanent types in common (CR 110.4), judged as the spell is cast (CR
// 601.2c) and again as it resolves (CR 608.2b), on the types after the
// layers, so two Kindred permanents with no other type in common do not
// qualify. The exchange is all or nothing (CR 701.12a), and two permanents
// one player controls exchange nothing (CR 701.12b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8be783b2-7394-411a-8ab5-a8fffe8d714c",
		Name:         "Role Reversal",
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetPermanent("target permanent"),
			effects.Distinct(effects.SharesAPermanentTypeWithTarget(
				effects.TargetPermanent("another target permanent that shares a permanent type with it"), 0)),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			a, okA := ctx.ClauseTarget(0)
			b, okB := ctx.ClauseTarget(1)
			if !okA || !okB || len(ctx.LegalTargets()) != 2 {
				return nil
			}
			return effects.ExchangeControl{A: a.ID, B: b.ID, Label: "Role Reversal — exchange control"}.Apply(ctx)
		},
	})
}
