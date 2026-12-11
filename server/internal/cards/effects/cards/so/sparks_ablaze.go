package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sparks Ablaze — Instant {R} (Year of the Frog, Arena Alchemy; #6479):
//
//	"Sparks Ablaze deals 2 damage to target creature or planeswalker. If
//	 that creature or planeswalker would die this turn, exile it instead.
//	 The next planeswalker spell you cast costs {1} less to cast."
//
// Each sentence is a step, in printed order. The exile rider is the spell's
// own, put on the target whether or not the damage is dealt (CR 614.1a, the
// Smite the Deathless shape; ExileIfItWouldDieThisTurn reads any permanent).
// The discount is a one-use promise about the next planeswalker spell, with
// no stated end (so it does not lapse at end of turn, GrantNextSpellPromise
// NoExpiry); a spell that is not a planeswalker leaves it for the next one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "080ee54c-a909-417e-8e92-10527f298d35",
		Name:         "Sparks Ablaze",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerRemove),
		Targets:      effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				ctx.RecordStep(sparksAblazeRecord, []uuid.UUID{id})
				return effects.DealDamage{Source: ctx.Source(), Target: id, Amount: 2}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				if ids := ctx.StepRecord(sparksAblazeRecord).IDs; len(ids) > 0 {
					return effects.ExileIfItWouldDieThisTurn{Target: ids[0]}.Apply(ctx)
				}
				return nil
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.GrantNextSpellPromise{From: "Sparks Ablaze", NoExpiry: true, Promise: game.NextSpellPromise{
					Filter: game.PermissionFilter{CardType: "planeswalker"},
					Reduce: 1,
					Text:   "The next planeswalker spell you cast costs {1} less to cast.",
				}}.Apply(ctx)
			}),
		),
	})
}

// sparksAblazeRecord is the creature or planeswalker that was dealt damage.
const sparksAblazeRecord = "sparks-ablaze/target"
