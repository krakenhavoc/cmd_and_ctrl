package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Weight of Spires — Instant {R} (Dissension, S82 gap batch d076, #5598):
//
//	"Weight of Spires deals damage to target creature equal to the number of
//	 nonbasic lands that creature's controller controls."
//
// Anathemancer's count: the nonbasic lands (a land without the basic supertype,
// through the layers) that the target creature's controller controls as the spell
// resolves (CR 608.2h), that controller being the creature's as it last was if it
// has gone, though a creature that has gone makes the whole spell do nothing
// (CR 608.2b). With none the spell deals no damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "722324de-3e77-4a22-aa07-7f8a21be76c2",
		Name:         "Weight of Spires",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			creature, found := ctx.Game.LookupCardForEffect(id)
			if !found {
				return nil
			}
			n := 0
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.Controller == creature.Controller && c.IsLand() && !effects.IsBasicLand(c) {
					n++
				}
			}
			if n <= 0 {
				return nil
			}
			return effects.DealDamage{Source: ctx.Source(), Target: id, Amount: n}.Apply(ctx)
		},
	})
}
