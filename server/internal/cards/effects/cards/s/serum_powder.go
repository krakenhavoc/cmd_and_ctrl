package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Serum Powder — Artifact {3} (Darksteel, S82 #6126):
//
//	"{T}: Add {C}.
//	 Any time you could mulligan and this card is in your hand, you may
//	 exile all the cards from your hand, then draw that many cards. (You
//	 can do this in addition to taking mulligans.)"
//
// The mana ability is Sol Ring's shape. The second paragraph is the
// mulligan window's third answer (MulliganExileHand,
// game/mulligan_exile_hand.go): offered to the seat whose turn it is to
// keep or mulligan while this card is in its hand. The hand goes to
// exile face up, the seat draws as many, and it decides again on the
// new hand. It is not a mulligan, so the London mulligan's bottom count
// does not change.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "4e734493-9cb8-4409-8a30-cc15d519a27e",
		Name:              "Serum Powder",
		Completeness:      effects.CompletenessFull,
		MulliganExileHand: true,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
	})
}
