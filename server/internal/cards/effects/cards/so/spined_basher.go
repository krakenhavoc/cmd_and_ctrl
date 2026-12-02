package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spined Basher — Creature — Zombie Beast {2}{B}, 3/1 (Onslaught, S82, #5610):
//
//	"Morph {2}{B}"
//
// Morph alone: the face-down cast and the turn-up are the keyword's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "4891923b-9c8c-4816-9623-d9362e4eb503",
		Name:             "Spined Basher",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{B}")},
	})
}
