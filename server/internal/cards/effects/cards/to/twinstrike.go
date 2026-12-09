package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Twinstrike — Instant {3}{B}{R} (Dissension, S82 gap batch d076, #5598):
//
//	"Twinstrike deals 2 damage to each of two target creatures.
//	 Hellbent — Destroy those creatures instead if you have no cards in hand."
//
// Swelter's exactly-two target clause. The hand is read as the spell resolves
// (CR 608.2c), so a card cast or discarded in response changes which half runs;
// with no cards in hand each target still legal is destroyed (CR 701.8) rather
// than damaged, and a target that has become illegal is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6d890c2a-2ed7-429d-a2b2-d261397f838d",
		Name:         "Twinstrike",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("two target creatures").WithCount(2, 2),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerRemove),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if effects.CardsInHand(ctx.Game, ctx.Controller()) == 0 {
				return effects.DestroyEachLegalTarget(item, ctx)
			}
			return effects.DealDamageToEachLegalTarget(2)(item, ctx)
		},
	})
}
