package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Return to Dust — Instant {2}{W}{W} (EDHREC rank 1576):
//
//	"Exile target artifact or enchantment. If you cast this spell
//	 during your main phase, you may exile up to one other target
//	 artifact or enchantment."
//
// Two clauses (Clauses): the required "target artifact or enchantment"
// and an "up to one other" clause whose predicate is only true during
// the caster's own main phase, so outside it the second clause has no
// legal target at all and a second pick is refused at announce rather
// than silently ignored. The step cannot change between cast and
// resolution (a step ends only with an empty stack), so the same test
// at resolution (CR 608.2b) agrees. A copy made on the stack inherits both
// targets but wasn't cast (CR 707.10), so it exiles only the first, as the
// card's ruling says; a copy of a card that was cast (CR 707.12) exiles both.
func init() {
	mainPhaseOnly := func(g *game.Game, caster uuid.UUID, _ game.Card) bool {
		return effects.B14InYourMainPhase(g, caster)
	}
	effects.Register(effects.Spec{
		OracleID:     "3029df1d-d02a-4fed-8ab4-000a2096f823",
		Name:         "Return to Dust",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
		Targets: effects.Clauses(
			effects.TargetPermanent("target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
			effects.Distinct(effects.TargetPermanent("up to one other target artifact or enchantment (your main phase only)",
				effects.And(effects.Or(effects.Artifact(), effects.Enchantment()), mainPhaseOnly)).WithCount(0, 1)),
		),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for i, t := range item.Targets {
				if i > 0 && item.IsCopy {
					if c, ok := ctx.Game.LookupCardForEffect(item.SourceCardID); !ok || !c.CardCopy {
						break
					}
				}
				if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
					continue
				}
				if err := (effects.ExileTarget{Target: t.ID}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
