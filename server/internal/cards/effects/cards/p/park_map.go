package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Park Map — {1} Artifact (Unfinity, S7-31/#6479):
//
//	"{1}, Sacrifice this artifact: Search your library for a land card that
//	 doesn't have the same art as a permanent you control, reveal it, put
//	 it into your hand, then shuffle."
//
// "The same art" is the same Scryfall illustration (PrintedFacts.
// IllustrationID, the front face's), so two printings that reuse one
// artwork share it. It needs no Tagger data. A land whose artwork is
// unknown (no printing, so a hand-built card) is not offered: nothing says
// it has different art. A permanent with no illustration (a token, a copy
// of a card that was never imported) has none to match. The candidates are
// listed when the search starts, from the permanents on the battlefield
// then; the sacrifice is a cost, so the Map's own art no longer counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4c74ac17-ee30-4131-bc22-3defc8546cb8",
		Name:         "Park Map",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Sacrifice this artifact: Search your library for a land card that doesn't have the same art as a permanent you control, reveal it, put it into your hand, then shuffle.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				seen := map[string]bool{}
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller != item.Controller {
						continue
					}
					if p := c.Facts(); p != nil && p.IllustrationID != "" {
						seen[p.IllustrationID] = true
					}
				}
				return effects.SearchLibrary{
					Player: item.Controller,
					Predicate: func(c game.Card) bool {
						p := c.Facts()
						return c.IsLand() && p != nil && p.IllustrationID != "" && !seen[p.IllustrationID]
					},
					Dest:    game.ZoneHand,
					Limit:   1,
					Reveal:  true,
					Shuffle: true,
					Reason:  "Park Map — a land card with different art from every permanent you control, to your hand",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
