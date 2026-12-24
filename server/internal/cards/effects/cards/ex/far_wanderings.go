package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Far Wanderings — Sorcery {2}{G} (Commander 2018, S82 older-set gap c008, #5526):
//
//	"Search your library for a basic land card, put that card onto the battlefield
//	 tapped, then shuffle.
//	 Threshold — If there are seven or more cards in your graveyard, instead search
//	 your library for up to three basic land cards, put them onto the battlefield
//	 tapped, then shuffle."
//
// Threshold (CR 207.2c) is read as the spell resolves, before it goes to the
// graveyard, so Far Wanderings does not count itself. Either search is Boundless
// Realms' basic-land search onto the battlefield tapped, with one card or up to
// three.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2ef797ef-c05f-4309-85c7-1bd151dac3fa",
		Name:         "Far Wanderings",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			limit, upTo := 1, false
			if p := ctx.Game.PlayerByIDForEffect(ctx.Controller()); p != nil && p.Graveyard.Size() >= 7 {
				limit, upTo = 3, true
			}
			return effects.SearchLibrary{
				Player:        ctx.Controller(),
				Predicate:     effects.IsBasicLand,
				Dest:          game.ZoneBattlefield,
				Limit:         limit,
				UpTo:          upTo,
				Shuffle:       true,
				TappedOnEntry: true,
				Reason:        "Far Wanderings — a basic land card, tapped",
			}.Apply(ctx)
		},
	})
}
