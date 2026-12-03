package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Evil Boros Charm — Instant {B/R}{W/B} (Mystery Booster 2 playtest, S82 gap7
// f038, #6479):
//
//	"Choose one —
//	 • Evil Boros Charm deals 2 damage to any target and you gain 2 life.
//	 • Unblocked attacking creatures get +1/+0 until end of turn.
//	 • Create a 1/1 colorless Spirit creature token with lifelink and haste."
//
// Hearth Charm's modal shape. The pump is a mass effect whose set is locked as
// the mode resolves (CR 611.2c): the attacking creatures with no blocker then
// (the engine's own unblocked-attacker rule, CR 509.1h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b5c2b47a-3686-4d51-b9fc-c4a3be55f449",
		Name:         "Evil Boros Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Evil Boros Charm deals 2 damage to any target and you gain 2 life.",
				effects.TargetAny(),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					if t, ok := effects.ModeTarget(ctx, occ); ok {
						if err := (effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 2}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.GainLife{Amount: 2}.Apply(ctx)
				}),
				game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 2)), Answers: game.AnswerRemove, LifeGain: 2}),
			effects.ModeDoing("Unblocked attacking creatures get +1/+0 until end of turn.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.BoostUntilEOT{Match: effects.And(effects.IsAttackingCreature(), effects.UnblockedAttacker()), Power: 1, Label: "Evil Boros Charm — +1/+0"}.Apply(ctx)
				}),
			effects.ModeWithPurpose(effects.ModeDoing("Create a 1/1 colorless Spirit creature token with lifelink and haste.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.CreateToken{Template: effects.TokenCard("1/1 colorless Spirit with lifelink and haste"), N: 1}.Apply(ctx)
				}), game.Purpose{Tokens: 1}),
		),
	})
}
