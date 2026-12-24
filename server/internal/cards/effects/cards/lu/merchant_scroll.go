package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Merchant Scroll — Sorcery {1}{U} (EDHREC rank 2557):
//
//	"Search your library for a blue instant card, reveal that card,
//	 put it into your hand, then shuffle."
//
// The blue deck's Counterspell tutor. Type-and-colour-filtered search
// to hand, revealed, through the S22 chooser — Idyllic Tutor's shape
// (b06TutorToHand) with "blue instant" as the predicate. Colour is
// the card's own; a colourless instant with a blue hybrid symbol is
// blue by Scryfall's computed colours, as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86cebe2a-95e7-4f22-99cc-e805aeaf347e",
		Name:         "Merchant Scroll",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1},
		OnResolve: effects.B06TutorToHand("Merchant Scroll — a blue instant card", func(c game.Card) bool {
			return c.IsInstant() && c.HasColorWord("U")
		}),
	})
}
