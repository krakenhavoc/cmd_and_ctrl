package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Complicate — Instant {2}{U} (Onslaught):
//
//	"Counter target spell unless its controller pays {3}.
//	 Cycling {2}{U}
//	 When you cycle this card, you may counter target spell unless its
//	 controller pays {1}."
//
// Both halves are Spiketail Drake's counterTheTargetSpellUnlessPaid: the
// spell's controller is asked as the counter resolves, the stack waits
// for the answer, and a payment they can't fund counters it (CR 118.12a).
// Cycling is the keyword's own hand ability, and the cycle trigger fires
// from the graveyard (CR 702.29c). Its target is chosen as it goes on the
// stack, so with no spell to target it is removed (CR 603.3d), and the
// "you may" is asked as it resolves (CR 603.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fc09cbc0-2d28-44c6-b9a9-b95e9e58bb1b",
		Name:         "Complicate",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.CounterTheTargetSpellUnlessPaid("Complicate", "{3}")(ctx.Game, item)
		},
		Activated: []effects.ActivatedAbility{effects.Cycling("{2}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.Optional(
					effects.InGraveyard(effects.On(game.EventCycle, effects.Self, "Complicate — cycled: you may counter target spell unless its controller pays {1}",
						effects.CounterTheTargetSpellUnlessPaid("Complicate", "{1}"))),
					"Complicate — counter target spell unless its controller pays {1}?"),
				effects.TargetSpell("target spell"),
			),
		},
	})
}
