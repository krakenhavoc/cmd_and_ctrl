package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zombie Cutthroat — Creature — Zombie {3}{B}{B}, 3/4 (Scourge, S82 gap batch
// d030, #5608):
//
//	"Morph—Pay 5 life."
//
// A morph cost that is life, not mana (CR 702.37a, 702.37e): MorphPayLife(5).
// Turning it face up pays the 5 life as a cost (CR 119.4), so it is offered only
// to a player who can pay it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "a0b6aa7d-a8cd-4af7-8fb2-d2fa0861e123",
		Name:             "Zombie Cutthroat",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.MorphPayLife(5)},
	})
}
