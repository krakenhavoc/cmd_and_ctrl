package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Silverglade Elemental — Creature — Elemental {4}{G} 4/4 (Mercadian Masques,
// #5619):
//
//	"When this creature enters, you may search your library for a Forest card,
//	 put that card onto the battlefield, then shuffle."
//
// A Forest card is any land with the Forest subtype, not only a basic one
// (CR 205.3i). The search is optional and the library is shuffled either way;
// the Forest enters untapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a6d5d164-a06a-4383-b9d2-a7a33400631d",
		Name:         "Silverglade Elemental",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1, LandsUntapped: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Silverglade Elemental — you may search your library for a Forest card, put it onto the battlefield, then shuffle",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: effects.IsLandWithSubtype("Forest"),
						Dest:      game.ZoneBattlefield,
						Limit:     1,
						Optional:  true,
						Shuffle:   true,
						Reason:    "Silverglade Elemental — a Forest card onto the battlefield",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
