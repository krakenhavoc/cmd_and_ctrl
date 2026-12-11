package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sarkhan's Scorn — Instant {2}{R} (Jumpstart: Historic Horizons, Alchemy):
//
//	"Sarkhan's Scorn deals damage equal to the number of turns you have
//	 begun to target creature or planeswalker."
//
// The count is the caster's turn count as the spell resolves (CR 608.2c):
// every turn the caster has begun, extra turns included, and the one in
// progress if it is theirs. Cast on an opponent's turn it counts only the
// caster's own turns. Nothing is dealt to a target that has left (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7b3e354e-0fa3-4ae1-93b5-9ebc29e8b59e",
		Name:         "Sarkhan's Scorn",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			n := ctx.Game.TurnsBegunFor(item.Controller)
			for _, t := range ctx.LegalTargets() {
				return effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: n}.Apply(ctx)
			}
			return nil
		},
	})
}
