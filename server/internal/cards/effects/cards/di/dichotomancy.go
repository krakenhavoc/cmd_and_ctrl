package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dichotomancy — Sorcery {7}{U}{U} (Time Spiral, #5595, S82 gap batch d082):
//
//	"For each tapped nonland permanent target opponent controls, search that
//	 player's library for a card with the same name as that permanent. Put those
//	 cards onto the battlefield under your control, then that player shuffles.
//	 Suspend 3—{1}{U}{U}"
//
// The name multiset search (S82SeamSearchSameNameAsEach, Doubling Chant's rule
// game.SearchRuleSameNameAsEach, CR 201.2a): each tapped nonland permanent the
// target controls, read as the spell resolves, is a slot; the caster picks up
// to one card per slot from the opponent's library (the search names a
// quality, so it may come up short, CR 701.23b), puts them onto the
// battlefield under their own control, and the opponent's library is shuffled.
// Suspend 3 is Suspend.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "6d23f074-d84c-429b-9322-adc731f54a5b",
		Name:           "Dichotomancy",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Suspend(3, "{1}{U}{U}")},
		Targets:        effects.TargetPlayer("target opponent", effects.Opponent()),
		Purpose:        game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer || !ctx.IsTargetLegal(item.Targets[0]) {
				return nil
			}
			victim := item.Targets[0].ID
			var slots [][]string
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.Controller == victim && c.Tapped && !c.IsLand() {
					if names := effects.S82SeamPermanentNames(c); len(names) > 0 {
						slots = append(slots, names)
					}
				}
			}
			union := game.NameSlotsUnion(slots)
			if len(union) == 0 {
				return ctx.Game.ShuffleLibraryForEffect(victim)
			}
			return ctx.Game.SearchLibraryThenForEffect(game.SearchLibrarySpec{
				Player:       ctx.Controller(),
				LibraryOwner: victim,
				Source:       item.SourceCardID,
				Pred: func(c game.Card) bool {
					for _, n := range game.NamesOf(c) {
						if union[n] {
							return true
						}
					}
					return false
				},
				Dest:    game.ZoneBattlefield,
				Limit:   len(slots),
				UpTo:    true,
				Shuffle: true,
				Rule:    game.SearchRuleSameNameAsEach(slots),
				Reason:  "Dichotomancy — a card with the same name as each tapped nonland permanent",
			})
		},
	})
}
