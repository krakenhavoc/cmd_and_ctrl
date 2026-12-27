package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// All Shall Smolder in My Wake — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f218, seam S7-19, #6479):
//
//	"When you set this scheme in motion, destroy up to one target artifact, up
//	 to one target enchantment, and up to one target nonbasic land."
//
// Three independent target clauses, each "up to one" (CR 601.2c): each is
// chosen as the ability goes on the stack and re-checked as it resolves (CR
// 608.2b). Any controller's permanents may be chosen, the archenemy's own
// included; a permanent that is both an artifact and an enchantment may fill
// either clause (it is destroyed once).
//
// No simplification.
func init() {
	const name = "All Shall Smolder in My Wake"
	trigger := effects.WhenYouSetThisSchemeInMotion(name+" — destroy up to one target artifact, up to one target enchantment, and up to one target nonbasic land",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			var ids []uuid.UUID
			for i := range 3 {
				t, ok := ctx.ClauseTarget(i)
				if !ok || t.Kind != game.TargetCard {
					continue
				}
				ids = append(ids, t.ID)
			}
			ctx.Game.DestroyPermanentsForEffect(ids)
			return nil
		})
	trigger.Targets = effects.Clauses(
		effects.TargetPermanent("up to one target artifact", effects.Artifact()).WithCount(0, 1),
		effects.TargetPermanent("up to one target enchantment", effects.Enchantment()).WithCount(0, 1),
		effects.TargetPermanent("up to one target nonbasic land", effects.NonbasicLand()).WithCount(0, 1),
	)
	effects.Register(effects.Spec{
		OracleID:     "d088db7e-c36a-4a7e-9c57-0b50e743782a",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered:    []game.TriggeredAbility{trigger},
	})
}
