package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Release the Ants — Instant {1}{R} (Morningtide, #5592):
//
//	"Release the Ants deals 1 damage to any target. Clash with an opponent. If you
//	 win, return Release the Ants to its owner's hand. (Each clashing player reveals
//	 the top card of their library, then puts that card on their choice of the top
//	 or bottom. A player wins if their card had a greater mana value.)"
//
// Lightning Bolt's damage at 1, then Broken Ambitions' clash whose win marks the
// resolving spell so that its card goes to its owner's hand (OldD060ClashWonReturnSpell).
// With the one target illegal as this resolves the whole spell does nothing, clash
// included (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b420e429-9dec-4993-a45f-3458795e5cbe",
		Name:         "Release the Ants",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 1)), game.AnswerRemove),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			targets := ctx.LegalTargets()
			if len(targets) == 0 {
				return nil
			}
			if err := (effects.DealDamage{Source: ctx.Source(), Target: targets[0].ID, Amount: 1}).Apply(ctx); err != nil {
				return err
			}
			return effects.OldD060ClashThenReturnSpell(ctx)
		},
	})
}
