package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brittle Blast — Instant {2}{R} (Alchemy: Innistrad, S82 GAP8 g007, #6479):
//
//	"Creatures and planeswalkers your opponents control perpetually gain 'If
//	 this permanent would die, exile it instead.' Brittle Blast deals 5 damage
//	 to target creature or planeswalker."
//
// The gained replacement is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04) to each creature and planeswalker an opponent controls
// as the spell resolves: the replacement pipeline reads it off the permanent's
// composite key, so "this permanent" is the permanent itself. The grant comes
// first, so an opponent's target that the 5 damage kills is exiled. A card
// that leaves keeps it (it is perpetual), and it does nothing off the
// battlefield.
//
// No simplification.
func init() {
	const key = "brittle-blast/exile-instead-of-dying"
	effects.Register(effects.Spec{
		OracleID:     "4c095e91-b6ab-417f-94f3-684e64259f97",
		Name:         "Brittle Blast",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 5)), game.AnswerRemove),
		Grants: []effects.AbilityGrant{{
			Key:          key,
			Replacements: []game.ReplacementEffect{effects.OldB321ThisWouldDieExile("Brittle Blast's curse")},
			Text:         "If this permanent would die, exile it instead.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			opps := map[uuid.UUID]bool{}
			for _, o := range ctx.Opponents() {
				opps[o] = true
			}
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if (c.IsCreature() || c.IsPlaneswalker()) && opps[c.Controller] {
					if err := effects.PerpetuallyModifyCard(ctx, c.InstanceID, game.GrantAbilitiesMod(key)); err != nil {
						return err
					}
				}
			}
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok {
				return nil
			}
			return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 5}.Apply(ctx)
		},
	})
}
