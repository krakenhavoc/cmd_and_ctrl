package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Illusionary Informant — Creature — Bird Illusion {1}{U}, 1/3 (Conspiracy:
// Take the Crown, #5540):
//
//	"Draft this card face up.
//	 During the draft, you may turn this card face down. If you do, look
//	 at the next card drafted by a player of your choice.
//	 Flying"
//
// The draft-time lines are C2's draft's (internal/draft/conspiracy_look.go,
// #6102, CR 905.2c): a draft_action turns it face down and names the
// seat. In a game it is a 1/3 flier.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5e8c6894-c9ad-4a50-af13-c2d95395c71e",
		Name:            "Illusionary Informant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
	})
}
