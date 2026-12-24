package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Burn the Accursed — Instant {4}{R}:
//
//	"Burn the Accursed deals 5 damage to target creature and 2 damage to
//	 that creature's controller. If that creature would die this turn,
//	 exile it instead."
//
// One target. "That creature's controller" is read as the spell
// resolves, before the damage, while the creature is on the battlefield
// (CR 608.2h) — Minion Missile's reading. A target that has become
// illegal counters the spell (CR 608.2b), so the controller is not dealt
// the 2 either. The replacement is the spell's (ADR 0108 §1): the
// creature is marked whether or not its damage was dealt.
//
// The 5 and the 2 are one damage instance (one printed instruction, CR
// 615.8, ADR 0108 PR 0), dealt one event after the other as every
// multi-recipient instruction in the engine is.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b5aae42b-3fde-4f10-b85e-882c528badef",
		Name:         "Burn the Accursed",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.DamagingUntargetedPlayer(effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 5)), game.AnswerRemove)),
		// The exile rider waits for a prompt the damage asks (a CR 616 order; CR 608.2c, #4155).
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				victim, ok := ctx.Game.LookupCardForEffect(id)
				if !ok {
					return nil
				}
				// One sentence, one damage instance (CR 615.8, ADR 0108 PR 0).
				return ctx.Game.DamageInstanceForEffect(func() error {
					if err := (effects.DealDamage{Source: ctx.Source(), Target: id, Amount: 5}).Apply(ctx); err != nil {
						return err
					}
					return effects.DealDamage{Source: ctx.Source(), Target: victim.Controller, Amount: 2}.Apply(ctx)
				})
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				if _, ok := ctx.Game.LookupCardForEffect(id); !ok {
					return nil
				}
				return effects.ExileIfItWouldDieThisTurn{Target: id}.Apply(ctx)
			}),
		),
	})
}
