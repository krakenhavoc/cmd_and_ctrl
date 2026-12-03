package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Joyride Rigger — Creature — Goblin Rigger {3}{G}, 3/3 (Unstable, S82
// GAP7 f147, #6479):
//
//	"When this creature enters, it assembles a Contraption. (Put the top
//	 card of your Contraption deck face up onto one of your sprockets.)"
//
// The creature is the one assembling, so as a Rigger each Steamflogger
// Boss its controller controls doubles it (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3ed29c2-2d39-4397-855f-e9a3a40b3e07",
		Name:         "Joyride Rigger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Joyride Rigger — it assembles a Contraption", effects.Do(effects.Assemble{N: 1, ByThis: true})),
		},
	})
}
