package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Psionic Blast — Instant {2}{U} (Limited Edition Alpha, S82 OLD b900, #5642):
//
//	"Psionic Blast deals 4 damage to any target and 2 damage to you."
//
// Brothers of Fire's "any target and you" as one damage instance (CR 120.2),
// at 4 and 2; the 2 happens even if the target has become illegal.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7f221ad6-7ec4-483d-a6b5-1456c95c1cad",
		Name:         "Psionic Blast",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 4)), game.AnswerRemove),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB857TargetAndYou(effects.OldB857Fixed(4), effects.OldB857Fixed(2))(ctx.Game, item)
		},
	})
}
