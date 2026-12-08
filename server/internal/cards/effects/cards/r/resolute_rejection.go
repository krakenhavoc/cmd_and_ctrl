package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Resolute Rejection — Instant {1}{W} (Alchemy: Outlaws of Thunder Junction,
// S82 GAP7 f129, #6479):
//
//	"Target tapped creature perpetually loses all abilities, then Resolute
//	 Rejection deals 4 damage to it.
//	 Cycling {2}"
//
// The loss is a perpetual change on the creature's card (S7-04), made before
// the damage; the damage is dealt by the spell. A target that is no longer a
// legal tapped creature fizzles the spell (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3c1083c2-180a-4e26-96ba-24b3da2770ea",
		Name:         "Resolute Rejection",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 4)), game.AnswerRemove|game.AnswerRestrict),
		Targets:      effects.TargetCreature("target tapped creature", effects.TappedPermanent()),
		Activated:    []effects.ActivatedAbility{effects.Cycling("{2}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			if err := effects.PerpetuallyModifyCard(ctx, t.ID, game.LoseAllAbilitiesMod()); err != nil {
				return err
			}
			return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 4}.Apply(ctx)
		},
	})
}
