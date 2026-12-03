package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bear with Set's Mechanic — Creature — Bear {1}{G}, 2/2 (Mystery Booster 2
// playtest, S82 gap7 f173, seam S7-12):
//
//	"Vigilance
//	 Aggressive (During your turn, there is an additional combat phase
//	 after the first, and only creatures with aggressive may attack during
//	 it.)"
//
// Aggressive is a keyword the engine reads (game/aggressive.go): as the
// first combat phase of your turn ends, if you control a permanent with
// aggressive, an additional combat phase follows it, and in it every
// creature without aggressive can't attack. One phase however many
// permanents with aggressive you control: the keyword names "an additional
// combat phase" and restricts "it". The bear has vigilance, so it attacks in
// both combats untapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d89dfaa3-13ff-4336-97eb-592aaeb682d2",
		Name:            "Bear with Set's Mechanic",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance", "aggressive"},
	})
}
