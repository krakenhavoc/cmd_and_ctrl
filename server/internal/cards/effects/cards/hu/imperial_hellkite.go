package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Imperial Hellkite — Creature — Dragon {5}{R}{R}, 6/6:
//
//	"Flying
//	 Morph {6}{R}{R}
//	 When this creature is turned face up, you may search your library
//	 for a Dragon card, reveal it, put it into your hand, then shuffle."
//
// Brightglass Gearhulk's tutor with a Dragon filter and a count of one.
// Declining skips the search and the shuffle. The search is
// effects.MaySearchForSubtypeToHand, so the row declares its footprint
// (#10131).
//
// No simplification.
func init() {
	const label = "Imperial Hellkite — search for a Dragon card"
	effects.Register(effects.Spec{
		OracleID:         "99642419-ab24-4770-9f1c-84d2806441b5",
		Name:             "Imperial Hellkite",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{6}{R}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp(label, effects.Do(effects.MaySearchForSubtypeToHand{Subtype: "Dragon", Reason: label})),
		},
	})
}
