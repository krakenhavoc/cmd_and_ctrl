package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Melt Through — Instant {R} (Alchemy: The Brothers' War, S82 GAP8 g006,
// #6479):
//
//	"Melt Through deals 2 damage to any target. If it's a creature, it
//	 perpetually gains 'As long as this creature is on the battlefield,
//	 damage isn't removed from it during cleanup steps.'"
//
// The gained ability is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04): the cleanup exemption (AbilityGrant.
// DamageStaysThroughCleanup), which the cleanup step reads off the creature's
// composite key and which does nothing anywhere but the battlefield. "If it's
// a creature" asks the target as the spell resolves, after the damage.
//
// No simplification.
func init() {
	const key = "melt-through/damage-stays"
	effects.Register(effects.Spec{
		OracleID:     "10f2ecec-1b81-4e8d-a2f9-2ef69934b786",
		Name:         "Melt Through",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerRemove),
		Grants: []effects.AbilityGrant{{
			Key:                       key,
			DamageStaysThroughCleanup: true,
			Text:                      "As long as this creature is on the battlefield, damage isn't removed from it during cleanup steps.",
		}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok {
				return nil
			}
			if err := (effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 2}).Apply(ctx); err != nil {
				return err
			}
			if t.Kind != game.TargetCard {
				return nil
			}
			c, found := ctx.Game.LookupCardForEffect(t.ID)
			if !found || !c.IsCreature() {
				return nil
			}
			if z := ctx.Game.FindCardZoneForEffect(t.ID); z == nil || z.Kind != game.ZoneBattlefield {
				return nil
			}
			return effects.PerpetuallyModifyCard(ctx, t.ID, game.GrantAbilitiesMod(key))
		},
	})
}
