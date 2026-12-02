package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tarox Bladewing — Legendary Creature — Dragon {2}{R}{R}{R}, 4/3 (Future
// Sight, #5594):
//
//	"Flying, haste
//	 Grandeur — Discard another card named Tarox Bladewing: Tarox Bladewing
//	 gets +X/+X until end of turn, where X is its power."
//
// Grandeur is an ordinary activated ability (Skoa, Embermage's shape): the
// discard of another card by that name is its only cost, and "another" is any
// other copy in hand since this one is on the battlefield. X is read once, as
// the ability resolves (Yew Spirit's +X/+X, CR 611.2c), so a second activation
// sees the power the first one left.
//
// No simplification.
func init() {
	const name = "Tarox Bladewing"
	effects.Register(effects.Spec{
		OracleID:        "e195f2f8-2db7-46b8-948c-c3c27f2e5825",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Grandeur — Discard another card named Tarox Bladewing: Tarox Bladewing gets +X/+X until end of turn, where X is its power.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.DiscardCardsMatching(1, "another card named Tarox Bladewing", func(c game.Card) bool { return c.Name == name }),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				c, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok {
					return nil
				}
				x := c.PowerForComparison()
				return effects.BoostUntilEOT{Target: item.SourceCardID, Power: x, Toughness: x, Label: "Tarox Bladewing — +X/+X"}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
