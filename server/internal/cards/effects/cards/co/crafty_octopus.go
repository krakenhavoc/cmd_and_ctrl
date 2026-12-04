package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crafty Octopus — Host Creature — Octopus Rigger {2}{U}, 1/3 (Unstable, S82 GAP7 f153, #6479):
//
//	"When this creature enters, this creature assembles a Contraption. (Put the
//	 top card of your Contraption deck face up onto one of your sprockets.)"
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability. It is a Rigger, so each Steamflogger Boss you control doubles the assemble (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4c8a729a-d30a-43f5-bb60-1cb5588760b1",
		Name:         "Crafty Octopus",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.WhenThisEnters("Crafty Octopus — assemble a Contraption", effects.Do(effects.Assemble{N: 1, ByThis: true}))),
		},
	})
}
