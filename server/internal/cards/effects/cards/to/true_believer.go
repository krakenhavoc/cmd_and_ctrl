package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// True Believer — Creature — Human Cleric {W}{W}, 2/2 (Onslaught, #5610):
//
//	"You have shroud. (You can't be the target of spells or abilities.)"
//
// Ivory Mask's player shroud (CR 702.18b), on a creature: it lasts while
// the permanent is on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "5a0cd4dd-2212-4408-819e-0cb7c150418b",
		Name:           "True Believer",
		Completeness:   effects.CompletenessFull,
		PlayerKeywords: []string{effects.KeywordShroud},
	})
}
