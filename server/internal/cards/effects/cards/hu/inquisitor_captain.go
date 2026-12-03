package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Inquisitor Captain — Creature — Human Cleric {3}{W}, 3/3 (Alchemy:
// Innistrad, S82 GAP7 batch f109, #6479):
//
//	"Vigilance
//	 When this creature enters, if you cast it and there are twenty or
//	 more creature cards with mana value 3 or less among cards in your
//	 graveyard, hand, and library, seek two creature cards with mana value
//	 3 or less. Put one of them onto the battlefield and shuffle the other
//	 into your library."
//
// The intervening if (CR 603.4) is checked as the ability triggers and as
// it resolves; "if you cast it" is the entering permanent's cast
// provenance. The seek (seek.go, seam S7-03) takes two different cards at
// random into the hand; the controller then chooses which enters and the
// other is shuffled into the library. See effects.S82F109InquisitorCaptainEnters.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "203fcca2-943c-4ea1-a5e0-88b42c24ae6d",
		Name:            "Inquisitor Captain",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Purpose:         game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.S82F109InquisitorCaptainEnters("Inquisitor Captain — seek two creature cards with mana value 3 or less; one enters, the other is shuffled into your library"),
		},
	})
}
