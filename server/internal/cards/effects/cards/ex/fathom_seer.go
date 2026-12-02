package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fathom Seer — Creature — Illusion {1}{U}, 1/3 (Time Spiral, S82, #5553,
// #5555):
//
//	"Morph—Return two Islands you control to their owner's hand. (You may
//	 cast this card face down as a 2/2 creature for {3}. Turn it face up
//	 any time for its morph cost.)
//	 When this creature is turned face up, draw two cards."
//
// The morph cost is the S82 return cost (game.FaceDownCast.FaceUpReturn):
// turning it face up is offered only while its controller controls two
// Islands, and the two the player names go to their owners' hands as the
// special action is taken (CR 702.37e). "Island" is the land subtype, read
// through the layers. The draw is an ordinary "when this is turned face up"
// trigger, so it also fires when an effect turns it up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "ee042d57-dfca-4639-aa3f-7c7c9336ff57",
		Name:             "Fathom Seer",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.MorphReturn("Island", 2)},
		Purpose:          game.Purpose{Draws: 2},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Fathom Seer — draw two cards", effects.Do(effects.DrawCards{N: 2})),
		},
	})
}
