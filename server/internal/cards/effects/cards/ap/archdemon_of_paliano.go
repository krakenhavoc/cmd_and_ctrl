package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Archdemon of Paliano — Creature — Demon {2}{B}{B}, 5/4 (Conspiracy: Take
// the Crown, #5540):
//
//	"Draft this card face up.
//	 As long as this card is face up during the draft, you can't look at
//	 booster packs and must draft cards at random. After you draft three
//	 cards this way, turn this card face down. (You may look at cards as
//	 you draft them.)
//	 Flying"
//
// The draft-time lines are C2's draft's (internal/draft/conspiracy_flow.go,
// #6102, CR 905.2c): while it is face up its drafter's packs are hidden
// and each pick is made at random. In a game it is a 5/4 flier.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6ca0078f-d6b5-4643-b801-e7a98706f21c",
		Name:            "Archdemon of Paliano",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
	})
}
