package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Humble Budoka — Creature — Human Monk {1}{G}, 2/2 (Champions of Kamigawa,
// #5603):
//
//	"Shroud"
//
// A printed keyword: it can't be the target of spells or abilities, its own
// controller's included (CR 702.18a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9508efe6-0528-4a13-9961-c2a1b05085a6",
		Name:            "Humble Budoka",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"shroud"},
	})
}
