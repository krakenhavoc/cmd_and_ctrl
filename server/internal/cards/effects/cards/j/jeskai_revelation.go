package cardsj

import (
	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jeskai Revelation — Instant {4}{U}{R}{W}:
//
//	"Return target spell or permanent to its owner's hand. Jeskai
//	 Revelation deals 4 damage to any target. Create two 1/1 white Monk
//	 creature tokens with prowess. Draw two cards. You gain 4 life."
//
// Two target clauses (ADR 0065 §1): slot 0 is Venser's "target spell
// or permanent", slot 1 is "any target". Each is re-checked on its own
// at resolution, so a bounce target that left in response still lets
// the damage, the Monks, the draw and the life happen (CR 608.2b), and
// only both targets going illegal counters the spell.
//
// The sentences run in printed order. Returning a spell uses
// ReturnSpellToHand, so a spell that can't be countered still goes.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "61b6b1d1-4350-41c1-ac47-835b2831f24a",
		Name:         "Jeskai Revelation",
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetSpellOrPermanent("target spell or permanent", nil, nil),
			effects.TargetAny(),
		),
		Purpose: effects.WithAnswers(game.Purpose{
			Draws:    2,
			Tokens:   2,
			LifeGain: 4,
			Targets:  game.ForTargets(effects.DamageToTarget(1, 4)),
			// Slot 0 only; slot 1 is the damage.
			RemovesByBounce: true,
		}, game.AnswerRemove|game.AnswerMakesBlocker),
		// In printed order: each sentence waits for the prompt the one before asks
		// (the damage's CR 616 order, a dredge offer on the draws; CR 608.2c, #4155).
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				if t, ok := ctx.ClauseTarget(0); ok {
					return jeskaiRevelationReturn(ctx, t.ID)
				}
				return nil
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				if t, ok := ctx.ClauseTarget(1); ok {
					return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 4}.Apply(ctx)
				}
				return nil
			}),
			effects.CreateToken{Template: effects.TokenCard("1/1 white Monk with prowess"), N: 2},
			effects.DrawCards{N: 2},
			effects.GainLife{Amount: 4},
		),
	})
}

// jeskaiRevelationReturn is Venser's verb for one already-checked
// target: a spell goes back from the stack without being countered,
// a permanent is bounced.
func jeskaiRevelationReturn(ctx *effects.Context, id uuid.UUID) error {
	z := ctx.Game.FindCardZoneForEffect(id)
	if z == nil {
		return nil
	}
	switch z.Kind {
	case game.ZoneStack:
		return effects.ReturnSpellToHand{StackID: id}.Apply(ctx)
	case game.ZoneBattlefield:
		return effects.BounceToHand{Target: id}.Apply(ctx)
	}
	return nil
}
