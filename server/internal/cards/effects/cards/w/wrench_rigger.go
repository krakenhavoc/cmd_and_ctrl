package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wrench-Rigger — Creature — Goblin Rigger {R}, 1/1 (Unstable, S82 GAP7
// f151, #6479):
//
//	"When this creature enters, it assembles a Contraption. (Put the top card
//	 of your Contraption deck face up onto one of your sprockets.)"
//
// The creature is the one assembling, so as a Rigger each Steamflogger Boss
// you control doubles it (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d5444ebd-11e0-4301-88b5-e5d72d85cfb2",
		Name:         "Wrench-Rigger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Wrench-Rigger — assemble a Contraption",
				effects.Do(effects.Assemble{N: 1, ByThis: true})),
		},
	})
}
