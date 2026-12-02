package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ratcatcher — Creature — Ogre Rogue {4}{B}{B}, 4/4 (Dissension, S82 gap batch
// d074, #5598):
//
//	"Fear (This creature can't be blocked except by artifact creatures and/or
//	 black creatures.)
//	 At the beginning of your upkeep, you may search your library for a Rat
//	 card, reveal it, put it into your hand, then shuffle."
//
// Fear is the engine's keyword (Woebearer). The upkeep trigger is Elfhame
// Sanctuary's optional search over a Rat card, read as a card in the library:
// the player may decline, and a search may find nothing (CR 701.19b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "acba24c1-168c-473b-96bb-1ba836c69f22",
		Name:            "Ratcatcher",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"fear"},
		Purpose:         game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.AtYourUpkeep("Ratcatcher — search for a Rat card, put it into your hand, then shuffle",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: func(c game.Card) bool { return c.HasSubtypeWord("Rat") },
						Dest:      game.ZoneHand,
						Limit:     1,
						Reveal:    true,
						Shuffle:   true,
						Reason:    "Ratcatcher — search for a Rat card",
						Source:    item.SourceCardID,
					}.Apply(effects.NewContext(g, item))
				}),
				"Ratcatcher — search for a Rat card?"),
		},
	})
}
