package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ethereal Grasp — Instant {2}{U} (Alchemy: Jumpstart 2021, S82 GAP7 f116,
// #6479):
//
//	"Tap target creature. That creature perpetually gains "This creature
//	 doesn't untap during your untap step" and "{8}: Untap this creature.""
//
// The creature is tapped, then its card perpetually gains two abilities (S7-04),
// each a bundle this card registers (ADR 0093): the untap-step restriction
// (Battered Golem's) and the {8} activated untap. Both are permanent
// abilities, so they work wherever the card is a permanent, and the card
// keeps them through every zone.
//
// No simplification.
const (
	etherealGraspStay = "ethereal-grasp/doesnt-untap"
	etherealGraspFree = "ethereal-grasp/untap"
)

func init() {
	effects.Register(effects.Spec{
		OracleID:     "010b22f5-ea2f-4de2-b8b9-0439347a61d0",
		Name:         "Ethereal Grasp",
		Purpose:      game.Purpose{Answers: game.AnswerRestrict},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Grants: []effects.AbilityGrant{
			{
				Key:                   etherealGraspStay,
				UntapStepRestrictions: []game.UntapStepRestriction{effects.DoesntUntapDuringYourUntapStep()},
				Text:                  "This creature doesn't untap during your untap step.",
			},
			{
				Key: etherealGraspFree,
				Activated: []effects.ActivatedAbility{{
					Label:   "{8}: Untap this creature.",
					Cost:    effects.ManaCost("{8}"),
					Purpose: game.Purpose{Answers: game.AnswerValue},
					Effect:  effects.B31UntapSelf,
				}},
				Text: "{8}: Untap this creature.",
			},
		},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			if err := (effects.TapTarget{Target: t.ID}).Apply(ctx); err != nil {
				return err
			}
			return effects.PerpetuallyModifyCard(ctx, t.ID, game.GrantAbilitiesMod(etherealGraspStay), game.GrantAbilitiesMod(etherealGraspFree))
		},
	})
}
