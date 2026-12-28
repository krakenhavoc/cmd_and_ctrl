package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scroll of Fate — Artifact {3}:
//
//	"{T}: Manifest a card from your hand. (Put that card onto the
//	 battlefield face down as a 2/2 creature. Turn it face up any time
//	 for its mana cost if it's a creature card.)"
//
// You choose the card as the ability resolves. A hand of one card is
// not asked: that card is manifested. An empty hand manifests nothing.
// The card may be an instant, a sorcery, a land or a creature
// (CR 701.40a); a manifested instant or sorcery stays face down for
// good (CR 701.40g).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c15c13d2-8db9-4801-a1f0-f087f2551c92",
		Name:         "Scroll of Fate",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{T}: Manifest a card from your hand.",
			Cost:  effects.TapCost(),
			// A manifest is a face-down 2/2 creature: a blocker at instant speed.
			// It takes a card of the hand, and discards none (#7916).
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, FaceDown: 1, FaceDownFromHand: true},
			Effect:  effects.Do(effects.EachManifestsFromHand{N: 1}),
		}},
	})
}
