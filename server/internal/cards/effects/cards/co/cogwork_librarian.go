package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cogwork Librarian — Artifact Creature — Construct {4}, 3/3 (Conspiracy,
// #5557):
//
//	"Draft this card face up.
//	 As you draft a card, you may draft an additional card from that
//	 booster pack. If you do, put this card into that booster pack."
//
// Both lines work during the draft and are C2's draft's
// (internal/draft/conspiracy_flow.go, #6102, CR 905.2c): the extra card
// is taken with the pick and the Librarian goes into the pack it drafted
// from. In a game it is a 3/3 with no abilities, which is what the card
// is once the draft is over.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ec0d964e-ca2c-4252-8551-cf1916576653",
		Name:         "Cogwork Librarian",
		Completeness: effects.CompletenessFull,
	})
}
