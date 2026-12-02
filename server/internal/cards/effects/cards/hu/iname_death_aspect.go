package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Iname, Death Aspect — Legendary Creature — Spirit {4}{B}{B}, 4/4 (Champions
// of Kamigawa, #5603):
//
//	"When Iname enters, you may search your library for any number of Spirit
//	 cards, put them into your graveyard, then shuffle."
//
// Battalion Foot Soldier's optional unbounded search (zero up to every match),
// with the graveyard as the destination (Quiet Speculation's). "You may" lets
// the controller skip the search and the shuffle; the found cards are put
// into the graveyard, not discarded or milled (CR 701.23). "Spirit" is read
// through the Iname's text (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "46c7f465-304c-4c4b-a1f6-9707706dbf94",
		Name:         "Iname, Death Aspect",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Iname, Death Aspect — search your library for any number of Spirit cards, put them into your graveyard, then shuffle",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: func(c game.Card) bool { return c.HasSubtypeWord("Spirit") },
						Dest:      game.ZoneGraveyard,
						Unbounded: true,
						Shuffle:   true,
						Optional:  true,
						Source:    item.SourceCardID,
						Reason:    "Iname, Death Aspect — you may search for any number of Spirit cards",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
