package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Garbage Elemental — Creature — Elemental Rigger {4}{R}, 3/1 (Unstable,
// S82 GAP7 f146, #6479):
//
//	"When this creature enters, it assembles a Contraption. (Put the top
//	 card of your Contraption deck face up onto one of your sprockets.)
//	 Undying (When this creature dies, if it had no +1/+1 counters on it,
//	 return it to the battlefield under its owner's control with a +1/+1
//	 counter on it.)"
//
// The creature is the one assembling, so as a Rigger each Steamflogger
// Boss its controller controls doubles it (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bce2c828-ab6a-4508-8454-295b1478d87f",
		Name:            "Garbage Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordUndying},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Garbage Elemental — it assembles a Contraption", effects.Do(effects.Assemble{N: 1, ByThis: true})),
		},
	})
}
