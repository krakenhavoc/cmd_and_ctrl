package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Skyshroud Lookout — Creature — Elf Archer {1}{G}, 1/1 (Alchemy: Dominaria,
// S82 GAP7 batch f105, #6479):
//
//	"Reach
//	 When this creature enters, seek an Elf card."
//
// The seek (seek.go, seam S7-03) puts one Elf card of the library, chosen at
// random, into the hand, and nothing when the library holds none. "Elf" is
// read on the card in the library through its creature types (a changeling
// card is an Elf there as well, CR 702.73a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5ff34179-8697-4075-9f6f-4f97ff7781d0",
		Name:            "Skyshroud Lookout",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Skyshroud Lookout — seek an Elf card",
				effects.Do(effects.Seek{N: 1, Match: func(c game.Card) bool { return c.HasSubtypeWord("Elf") }})),
		},
	})
}
