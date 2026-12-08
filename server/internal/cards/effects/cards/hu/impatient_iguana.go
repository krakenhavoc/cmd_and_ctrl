package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Impatient Iguana — Creature — Lizard Wizard {1}{R}, 2/1 (Mystery Booster 2
// playtest, S82 seam S10-20, #6479):
//
//	"If Impatient Iguana is in your opening hand and you're not the starting
//	 player, you may reveal it. If you do, you become the starting player.
//	 Haste"
//
// A CR 103.6 opening-hand action (game/starting_player_reveal.go): asked once
// the mulligans are over, before turn one begins, one seat at a time in turn
// order from the starting player, so with several the last to reveal one takes
// the first turn. The revealed card stays in its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "13de3a23-b78c-4298-a10b-4da0cc07f046",
		Name:            "Impatient Iguana",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		OpeningHand:     effects.RevealToBecomeTheStartingPlayer(),
	})
}
