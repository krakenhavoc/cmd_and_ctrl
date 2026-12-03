package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Forestfolk — Creature — Elf Wizard {2}{U}{G}, 2/2 (Unknown Event, S82 gap7
// batch f057, #6479):
//
//	"When Forestfolk enters the battlefield, you may search your library for a
//	 basic land card, put it onto the battlefield tapped, then shuffle.
//	 When Forestfolk leaves the battlefield, draw a card."
//
// Two triggers (CR 603.2): Diligent Farmhand's tapped basic search, and a
// leaves-the-battlefield draw. The search is a "may": the player picks a card or
// none, and the library is shuffled either way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2724677f-7ae8-4e6b-9bd8-d8a76b31d0b4",
		Name:         "Forestfolk",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1, Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Forestfolk — you may search your library for a basic land card, put it onto the battlefield tapped, then shuffle", func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:        item.Controller,
					Predicate:     effects.IsBasicLand,
					Dest:          game.ZoneBattlefield,
					Limit:         1,
					Shuffle:       true,
					TappedOnEntry: true,
					Source:        item.SourceCardID,
					Reason:        "Forestfolk — a basic land card",
				}.Apply(effects.NewContext(g, item))
			}),
			effects.WhenThisLeaves("Forestfolk — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
