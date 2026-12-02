package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Putrid Raptor — Creature — Zombie Dinosaur Beast {4}{B}{B}, 4/4
// (Legions, #5608):
//
//	"Morph—Discard a Zombie card. (You may cast this card face down as a
//	 2/2 creature for {3}. Turn it face up any time for its morph cost.)"
//
// Gathan Raiders' discard morph cost narrowed to a Zombie card
// (MorphDiscardSubtype): the turn-up is offered only while its controller
// holds a Zombie card, and the card named must be one (CR 702.37e,
// 701.9a). The subtype is read off the card in hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "31b43ad8-a20b-4948-bfd2-56d7fe1a78f0",
		Name:             "Putrid Raptor",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.MorphDiscardSubtype("Zombie")},
	})
}
