package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TL;DR — Instant {B}{B} (Mystery Booster 2 playtest, #5465):
//
//	"Exile target creature if it has any abilities other than keywords.
//	 (Flying, protection, and partner are all keywords. See rule 702 for
//	 details. Landfall and scry aren't keywords; they're an ability word and
//	 a keyword action respectively. Yes, there's a difference.)"
//
// Any creature may be targeted; whether it has an ability other than a
// keyword (CR 702.1) is read as the spell resolves (CR 608.2b), through
// game.Card.HasNonKeywordAbility: a granted ability counts, a granted keyword
// does not, and a creature that lost all its abilities has none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "071de5f6-4b88-421c-847c-14efa774268d",
		Name:         "TL;DR",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok {
				return nil
			}
			if card, found := ctx.Game.LookupCardForEffect(t.ID); found && card.HasNonKeywordAbility() {
				return effects.ExileTarget{Target: t.ID}.Apply(ctx)
			}
			return nil
		},
	})
}
