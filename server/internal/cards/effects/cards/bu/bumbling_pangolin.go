package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bumbling Pangolin — Host Creature — Pangolin Beast {3}{R}, 2/2 (Unstable, S82 GAP7 f153, #6479):
//
//	"When this creature enters, you may destroy target artifact."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability. The target is chosen as the trigger goes on the stack and re-checked as it resolves; the "may" is asked as it resolves. Any artifact, including your own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "22600e35-cd8b-4e63-9de1-e96ad66cf719",
		Name:         "Bumbling Pangolin",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{EntersDestroys: "artifact"}, // #7716
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.WhenThisEnters("Bumbling Pangolin — you may destroy target artifact", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				return effects.MayChoice{Question: "Bumbling Pangolin — destroy that artifact?", Then: bumblingPangolinDestroy, Carry: []uuid.UUID{t.ID}}.Apply(ctx)
			}),
				effects.TargetPermanent("target artifact", effects.Artifact()))),
		},
	})
}

// bumblingPangolinDestroy is the "yes". An on-disk key: never renamed,
// never reused.
var bumblingPangolinDestroy = effects.MayYes("confirm/bumbling-pangolin-destroy", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if len(r.Carry) == 0 {
		return nil
	}
	return effects.DestroyTarget{Target: r.Carry[0]}.Apply(ctx)
})
