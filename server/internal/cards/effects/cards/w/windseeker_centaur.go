package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Windseeker Centaur — {1}{R}{R} Creature — Centaur 2/2 (Hero's Path promos, #6479):
//
//	"Vigilance"
//
// A vanilla vigilance creature, read through the layered view (CR 702.20).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b3d40cf7-a529-4bd0-8df7-231630a49bb8",
		Name:            "Windseeker Centaur",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
	})
}
