package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Knowing // Half the Battle — Sorcery // Sorcery, split {3}{U}{U} // {2}{R}
// (Unknown Event playtest, gap7 f061, #6479):
//
//	Knowing: "Draw three cards."
//	Half the Battle: "Search your library for a Battle card, reveal it, put it
//	 into your hand, then shuffle."
//
// A split card registers its halves as faces: Knowing under the bare oracle
// ID, Half the Battle under "<oracle>#1" (Dead // Gone's shape). The search
// names a quality (a Battle card), so the searcher may find nothing and the
// library is shuffled either way (CR 701.23b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "34f3b09e-b536-444d-a9f8-c0565ee84cba",
		Name:         "Knowing",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 3},
		OnResolve:    effects.ResolveSteps(effects.DrawCards{N: 3}),
	})
	effects.Register(effects.Spec{
		OracleID:     "34f3b09e-b536-444d-a9f8-c0565ee84cba#1",
		Name:         "Half the Battle",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.SearchLibrary{
				Player:    ctx.Controller(),
				Predicate: func(c game.Card) bool { return c.IsBattle() },
				Dest:      game.ZoneHand,
				Limit:     1,
				Reveal:    true,
				Shuffle:   true,
				Reason:    "Half the Battle — a Battle card",
			}.Apply(ctx)
		},
	})
}
