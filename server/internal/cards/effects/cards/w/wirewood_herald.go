package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wirewood Herald — Creature — Elf {1}{G}, 1/1 (Onslaught, #5610):
//
//	"When this creature dies, you may search your library for an Elf card,
//	 reveal that card, put it into your hand, then shuffle."
//
// Seedguide Ash's optional dies-search with Elvish Harbinger's Elf card: a
// "you may" asked as the trigger resolves (CR 603.5), a search for a stated
// quality that may find nothing (CR 701.23b), the card shown to the table
// and put into the hand. A Kindred card of the type counts, and so does a
// changeling card (CR 702.73a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a838374-fc40-4fb6-9d38-a96f01e7038a",
		Name:         "Wirewood Herald",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WhenThisDies("Wirewood Herald — search for an Elf card and put it into your hand",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: effects.LrwB1CardOfType("Elf"),
						Dest:      game.ZoneHand,
						Limit:     1,
						Reveal:    true,
						Shuffle:   true,
						Reason:    "Wirewood Herald — an Elf card",
					}.Apply(effects.NewContext(g, item))
				}), "Wirewood Herald — search your library for an Elf card?"),
		},
	})
}
