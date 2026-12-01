package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cogwork Spy — Artifact Creature — Bird Construct {3}, 2/1 (Conspiracy,
// #5557):
//
//	"Reveal this card as you draft it. You may look at the next card
//	 drafted from this booster pack.
//	 Flying"
//
// The draft-time line is C2's draft's (internal/draft/conspiracy_look.go,
// #6102, CR 905.2b): its drafter is shown the next card drafted from the
// pack it was drafted from. In a game it is a 2/1 flier.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "adfd33cb-086c-48f4-b443-ba971ff43684",
		Name:            "Cogwork Spy",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
	})
}
