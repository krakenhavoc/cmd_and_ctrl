package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magus of the Jar — Creature — Human Wizard {3}{U}{U}, 3/3 (Time Spiral, #5596):
//
//	"{T}, Sacrifice this creature: Each player exiles all cards from their
//	 hand face down and draws seven cards. At the beginning of the next end
//	 step, each player discards their hand and returns to their hand each
//	 card they exiled this way."
//
// Memory Jar on a body: the same effect (MemoryJarHandSwap, memory_jar_hands.go)
// behind the same cost, tapping and sacrificing the creature as the ability is
// activated (CR 602.2b), so a summoning-sick Magus cannot use it (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d547275a-bc31-4c05-9db3-27b5efe47bb1",
		Name:         "Magus of the Jar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this creature: Each player exiles all cards from their hand face down and draws seven cards. At the beginning of the next end step, each player discards their hand and returns to their hand each card they exiled this way.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Effect:  effects.MemoryJarHandSwap(),
		}},
	})
}
