package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Crash Pilot — Creature — Goblin Pilot {1}{R}, 2/1 (Alchemy:
// Aetherdrift, S82 GAP7 f093, #6479):
//
//	"Whenever this creature crews a Vehicle, that Vehicle gains haste until
//	 end of turn. At the beginning of the next end step, sacrifice that
//	 Vehicle. When you sacrifice a creature this way, it deals damage equal
//	 to its power to any target."
//
// Speedway Fanatic's crew trigger, then a delayed trigger of this creature
// (CR 603.7) at the next end step that sacrifices that Vehicle only while it
// is still the same permanent (CR 400.7). The sacrifice makes a CR 603.12
// reflexive trigger, only if a creature was sacrificed, carrying the
// Vehicle's power as it last existed (CR 608.2h); the Vehicle is the damage's
// source and the target is chosen as that trigger goes on the stack.
//
// No simplification.
func init() {
	const label = "Goblin Crash Pilot — that Vehicle gains haste until end of turn; sacrifice it at the beginning of the next end step"
	effects.Register(effects.Spec{
		OracleID:     "62741e6b-9412-4272-8b92-72e2e9162ce6",
		Name:         "Goblin Crash Pilot",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisCrewsOrSaddles(label, true, false, effects.OldF093CrashPilotCrews(label)),
		},
	})
}
