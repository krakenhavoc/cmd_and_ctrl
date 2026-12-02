package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gathan Raiders — Creature — Human Warrior {3}{R}{R}, 3/3 (Time Spiral,
// S82, #5580):
//
//	"Hellbent — This creature gets +2/+2 as long as you have no cards in
//	 hand.
//	 Morph—Discard a card. (You may cast this card face down as a 2/2
//	 creature for {3}. Turn it face up any time for its morph cost.)"
//
// Hellbent is a layer 7c self-pump that re-reads the hand
// (effects.DisSelfPumpWhileHellbent). The morph cost is the S82 discard
// cost (game.FaceDownCast.FaceUpDiscard): turning it face up is offered
// only while its controller has a card in hand, and the card the player
// names is discarded as the special action is taken (CR 702.37e, 701.9a),
// so discarding the last card turns up a 5/5.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "31ea0a21-9c47-4917-9df9-3469b6e5243d",
		Name:             "Gathan Raiders",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.MorphDiscard()},
		Static:           []game.StaticAbility{effects.DisSelfPumpWhileHellbent(2, 2)},
	})
}
