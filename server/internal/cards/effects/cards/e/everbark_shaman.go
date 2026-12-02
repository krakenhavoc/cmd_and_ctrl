package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Everbark Shaman — Creature — Treefolk Shaman {4}{G}, 3/5 (Morningtide, #5592):
//
//	"{T}, Exile a Treefolk card from your graveyard: Search your library for up
//	 to two Forest cards, put them onto the battlefield tapped, then shuffle."
//
// Moorland Haunt's graveyard-exile cost with a Treefolk predicate (read through
// the card's subtypes, so a changeling counts), then a stated-quality search
// (CR 701.23b, so it may find fewer than two) for Forest cards that enter tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cf319bc8-2aed-4c2c-8ae0-b669d2cf613e",
		Name:         "Everbark Shaman",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Exile a Treefolk card from your graveyard: Search your library for up to two Forest cards, put them onto the battlefield tapped, then shuffle.",
			Purpose: game.Purpose{Lands: 2, Answers: game.AnswerValue},
			Cost: effects.Plus(effects.TapCost(), effects.ExileFromGraveyard(1, "a Treefolk card", func(c game.Card) bool {
				return c.HasSubtypeWord("Treefolk")
			})),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.SearchLibrary{
					Player:        ctx.Controller(),
					Predicate:     func(c game.Card) bool { return c.HasSubtypeWord("Forest") },
					Dest:          game.ZoneBattlefield,
					Limit:         2,
					TappedOnEntry: true,
					Shuffle:       true,
					Reason:        "Everbark Shaman — search your library for up to two Forest cards",
				}.Apply(ctx)
			},
		}},
	})
}
