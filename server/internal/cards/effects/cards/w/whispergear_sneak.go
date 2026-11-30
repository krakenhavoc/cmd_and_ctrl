package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Whispergear Sneak — Artifact Creature — Construct {1}, 1/1 (Conspiracy,
// #5557):
//
//	"Draft this card face up.
//	 During the draft, you may turn this card face down. If you do, look
//	 at any unopened booster pack in the draft or any booster pack not
//	 being looked at by another player."
//
// The draft-time lines are C2's draft's (internal/draft/conspiracy_look.go,
// #6102, CR 905.2c): a draft_action turns it face down and names the
// pack. In a game it is a 1/1 with no abilities.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e40daee2-f9e6-489f-b3dd-274e5a6b8604",
		Name:         "Whispergear Sneak",
		Completeness: effects.CompletenessFull,
	})
}
