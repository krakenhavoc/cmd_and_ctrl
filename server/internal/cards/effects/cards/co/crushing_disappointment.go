package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crushing Disappointment — Instant {3}{B}:
//
//	"Each player loses 2 life. You draw two cards."
//
// Risky Shortcut's two sentences in the other order, at instant speed:
// every live player, the caster included, loses 2 life first, and only
// then does the caster draw. The order is the printed one and it
// matters: a caster at 2 life is dead at the next state check whatever
// the draws would have found. Life LOSS, not damage, so no prevention
// shield or lifelink sees it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "77a1958e-ee24-4305-9dad-da8372803be8",
		Name:         "Crushing Disappointment",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		// The draw waits for the prompts the life losses ask (a CR 616 order; CR
		// 608.2c, #4155).
		OnResolve: effects.ResolveSteps(
			effects.Instruction(effects.EachPlayerLosesTwoLife),
			effects.DrawCards{N: 2},
		),
	})
}
