package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Trove Mage — Creature — Human Wizard {2}{U}, 2/2 (Alchemy: Dominaria
// United, S82 GAP7 batch f107, #6479):
//
//	"When Trove Mage enters, seek an artifact card from among the top ten
//	 cards of your library, then shuffle."
//
// The seek is SeekFromTop (s82_gap7_f106_helpers.go, seam S7-03): one
// artifact card chosen at random among the top ten cards only, into the
// hand. The shuffle follows whether or not a card was found, as the text
// says "then shuffle".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "42c4f725-bc6a-40f6-aa88-1dd5cf5c70cc",
		Name:         "Trove Mage",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Trove Mage — seek an artifact card from among the top ten cards of your library, then shuffle",
				effects.Do(effects.SeekFromTop{Top: 10, N: 1, Match: func(c game.Card) bool { return c.IsArtifact() }}, effects.ShuffleLibrary{})),
		},
	})
}
