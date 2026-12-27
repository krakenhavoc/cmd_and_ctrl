package cardssh

import (
	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sinister Reflections — Instant {1}{U} (Alchemy: Innistrad: Midnight Hunt;
// S82 GAP7 batch f186, #6479):
//
//	"Conjure a duplicate of each of up to two target nontoken creatures you
//	 control into your hand."
//
// Each target still legal as the spell resolves (CR 608.2b) is duplicated
// (S7-13): a new card with that creature's printed characteristics and its
// perpetual changes, owned by the caster and put into their hand. Nothing
// is duplicated for a target that has left or become a token, and the
// spell does nothing when it has no legal target left.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9dfd295-0ed0-4b2e-b2d3-50f6052537da",
		Name:         "Sinister Reflections",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{EmptyWhen: game.EmptyWithoutTargets, Answers: game.AnswerValue},
		Targets: effects.TargetCreature("up to two target nontoken creatures you control",
			effects.YouControl(), effects.Not(effects.IsTokenPredicate())).WithCount(0, 2),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					ids = append(ids, t.ID)
				}
			}
			if len(ids) == 0 {
				return nil
			}
			_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, game.KeyedTail{}, ids...)
			return err
		},
	})
}
