package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nissa's Renewal — Sorcery {5}{G} (Commander 2021, S82 older-set gap c005, #5504):
//
//	"Search your library for up to three basic land cards, put them onto the
//	 battlefield tapped, then shuffle. You gain 7 life."
//
// Boundless Realms' search with a fixed three, then seven life. The life is gained
// after the search, which the run orders behind a search prompt.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6a6e0f0b-af11-40a5-b454-0aea2d1b99cf",
		Name:         "Nissa's Renewal",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1, LifeGain: 7},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.SearchLibrary{
					Player:        ctx.Controller(),
					Predicate:     effects.IsBasicLand,
					Dest:          game.ZoneBattlefield,
					Limit:         3,
					UpTo:          true,
					Shuffle:       true,
					TappedOnEntry: true,
					Reason:        "Nissa's Renewal — up to three basic lands, tapped",
				}.Apply(ctx)
			}),
			effects.GainLife{Amount: 7},
		),
	})
}
