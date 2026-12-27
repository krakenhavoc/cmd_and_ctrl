package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mana Tithe — Instant {W} (Planar Chaos, #5595):
//
//	"Counter target spell unless its controller pays {1}."
//
// Force Spike in white: the pay-unless prompt goes to the targeted spell's
// controller (CR 118.12), and a payment they can't fund counters it. A
// target gone by resolution does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "948217ac-289e-455f-8c7c-519aa75fa345",
		Name:         "Mana Tithe",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.CounterTheTargetSpellUnlessPaid("Mana Tithe", "{1}")(ctx.Game, item)
		},
	})
}
