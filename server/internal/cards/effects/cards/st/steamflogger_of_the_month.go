package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Steamflogger of the Month — Creature — Goblin Rigger {3}{R}{R}, 3/3
// (Unstable, S82 GAP7 f144, #6479):
//
//	"When this creature enters, it assembles a Contraption for each
//	 Contraption you control."
//
// The count is the Contraptions you control as the trigger resolves (CR
// 608.2h), and the creature is the one assembling, so as a Rigger each
// Steamflogger Boss you control doubles it (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "657de352-940f-4201-9c65-5d127de95055",
		Name:         "Steamflogger of the Month",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Steamflogger of the Month — assemble a Contraption for each Contraption you control",
				effects.Do(effects.Assemble{PerContraption: true, ByThis: true})),
		},
	})
}
