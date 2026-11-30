package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Wretched — Creature — Demon {3}{B}{B}, 2/5 (Legends, S82 OLD batch 878,
// #5639):
//
//	"At end of combat, gain control of all creatures blocking this creature for
//	 as long as you control this creature."
//
// Wall of Nets' end of combat step trigger, taking the blockers instead of
// exiling them: each creature still blocking the Wretched as the step begins is
// stolen with the "for as long as you control this creature" duration (CR
// 611.2b), so it goes home when the Wretched leaves or changes hands. A
// Wretched that is gone or is a new object by then takes nothing.
//
// No simplification.
func init() {
	const label = "The Wretched — gain control of all creatures blocking this creature for as long as you control it"
	effects.Register(effects.Spec{
		OracleID:     "27af77e5-6680-43d3-9202-40be9b5d14a0",
		Name:         "The Wretched",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtEachStep(game.StepEndCombat, label, effects.OldB878GainControlOfBlockers(label)),
		},
	})
}
