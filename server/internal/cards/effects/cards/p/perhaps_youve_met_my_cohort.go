package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Perhaps You've Met My Cohort — Scheme (DCI promo, GAP7 batch f214,
// seam S7-19, ADR 0231):
//
//	"When you set this scheme in motion, search your library for a
//	 planeswalker card, put it onto the battlefield, then shuffle your
//	 library."
//
// Arena Rector's search: any planeswalker card, onto the battlefield; a
// search with a stated quality may find nothing (CR 701.23b), and the
// library is shuffled either way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a5610989-2ad8-48a3-a86b-38e3730d8f39",
		Name:         "Perhaps You've Met My Cohort",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Perhaps You've Met My Cohort — search your library for a planeswalker card and put it onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.SearchLibrary{
						Player:    ctx.Controller(),
						Predicate: func(c game.Card) bool { return c.IsPlaneswalker() },
						Dest:      game.ZoneBattlefield,
						Limit:     1,
						Shuffle:   true,
						Reason:    "Perhaps You've Met My Cohort — a planeswalker card",
					}.Apply(ctx)
				}),
		},
	})
}
