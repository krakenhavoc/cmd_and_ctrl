package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Steady-Handed Mook — Creature — Human Rigger {2}{B}, 1/1 (Unstable, S82
// GAP7 f149, #6479):
//
//	"Deathtouch
//	 When this creature enters, it assembles a Contraption. (Put the top card
//	 of your Contraption deck face up onto one of your sprockets.)"
//
// The creature is the one assembling, so as a Rigger each Steamflogger Boss
// you control doubles it (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4928262c-96eb-475f-ae91-2db82f749cd0",
		Name:            "Steady-Handed Mook",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Steady-Handed Mook — assemble a Contraption",
				effects.Do(effects.Assemble{N: 1, ByThis: true})),
		},
	})
}
