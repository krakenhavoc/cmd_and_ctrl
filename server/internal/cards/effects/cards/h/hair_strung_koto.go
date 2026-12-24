package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hair-Strung Koto — Artifact {6} (Champions of Kamigawa, #5603):
//
//	"Tap an untapped creature you control: Target player mills a card."
//
// Opposition's cost: tapping a creature is not the {T} symbol (CR 302.6), so a
// creature that arrived this turn can pay it. The target is any player,
// yourself included, and mills one card as it resolves (CR 701.17a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f7944c30-d226-4cb9-931d-6e9f2fe5cb42",
		Name:         "Hair-Strung Koto",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap an untapped creature you control: Target player mills a card.",
			Purpose: game.Purpose{TargetMills: 1},
			Cost:    effects.TapAnUntapped("an untapped creature you control", effects.Creature()),
			Targets: effects.TargetPlayer("target player"),
			Effect:  effects.B31MillChosenPlayer(1),
		}},
	})
}
