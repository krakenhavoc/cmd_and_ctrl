package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Raven Guild Initiate — Creature — Human Wizard {2}{U}, 1/4 (Onslaught,
// #5608):
//
//	"Morph—Return a Bird you control to its owner's hand. (You may cast
//	 this card face down as a 2/2 creature for {3}. Turn it face up any time
//	 for its morph cost.)"
//
// Fathom Seer's return morph cost (MorphReturn) for one Bird: the turn-up
// is offered only while its controller controls a Bird other than the
// face-down permanent, and the permanent named must be one (CR 702.37e).
// The Bird's creature type is read as it is now (a changeling counts).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "67a1529f-aa37-4df8-97e3-5b1d8c03a76f",
		Name:             "Raven Guild Initiate",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.MorphReturn("Bird", 1)},
	})
}
