package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// First Stage of Magic Design — Instant {W}{U}{B}{R}{G} (Unknown Event, S82
// gap7 batch f057, #6479):
//
//	"You gain 3 life. Draw three cards. Add {B}{B}{B}. This spell deals 3
//	 damage to any target. Target creature gets +3/+3 until end of turn."
//
// Two independent target clauses (CR 601.2c), the any-target and the creature,
// each re-judged as the spell resolves (CR 608.2b). The instructions run in
// printed order.
//
// No simplification.
func init() {
	purpose := effects.ForTargets(effects.DamageToTarget(0, 3), effects.BenefitUntilEOT(1, 3, 3))
	purpose.Draws = 3
	effects.Register(effects.Spec{
		OracleID:     "c42ea780-2fe9-4f90-9cff-42446450aa8e",
		Name:         "First Stage of Magic Design",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(purpose, game.AnswerPump|game.AnswerRemove),
		Targets: effects.Clauses(
			effects.TargetAny(),
			effects.TargetCreature("target creature"),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if err := (effects.GainLife{Player: ctx.Controller(), Amount: 3}).Apply(ctx); err != nil {
				return err
			}
			if err := (effects.DrawCards{Player: ctx.Controller(), N: 3}).Apply(ctx); err != nil {
				return err
			}
			if err := (effects.AddMana{Produced: "{B}{B}{B}"}).Apply(ctx); err != nil {
				return err
			}
			if t, ok := ctx.ClauseTarget(0); ok {
				if err := (effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 3}).Apply(ctx); err != nil {
					return err
				}
			}
			if t, ok := ctx.ClauseTarget(1); ok && t.Kind == game.TargetCard {
				return effects.BoostUntilEOT{Target: t.ID, Power: 3, Toughness: 3, Label: "First Stage of Magic Design — +3/+3"}.Apply(ctx)
			}
			return nil
		},
	})
}
