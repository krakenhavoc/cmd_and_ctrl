package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Topple the Statue — Instant {2}{W} (War of the Spark, #5520):
//
//	"Tap target permanent. If it's an artifact, destroy it.
//	 Draw a card."
//
// The artifact check is made on the target as it stands after it is tapped
// (CR 608.2c); a target that is illegal on resolution is not tapped or
// destroyed, and with its only target illegal the spell does not resolve, so
// no card is drawn (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3883f5de-92bf-4692-80e5-f03365bf7112",
		Name:         "Topple the Statue",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target permanent", effects.Permanent()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var target uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					target = t.ID
					break
				}
			}
			if target == uuid.Nil {
				return nil
			}
			if err := (effects.TapTarget{Target: target}).Apply(ctx); err != nil {
				return err
			}
			if c, ok := ctx.Game.LookupCardForEffect(target); ok && c.IsArtifact() {
				if err := (effects.DestroyTarget{Target: target}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
}
