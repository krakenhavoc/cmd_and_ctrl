package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Miscast — Instant {U} (Core Set 2021, #5511):
//
//	"Counter target instant or sorcery spell unless its controller pays {3}."
//
// Flusterstorm's clause (instantOrSorcerySpell) with Complicate's
// counter-unless-paid at {3}: the spell's controller is asked to pay as it
// resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e08c71aa-d35c-4c20-b4db-ae9d36ee3169",
		Name:         "Miscast",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetInstantOrSorcerySpell("target instant or sorcery spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.CounterTheTargetSpellUnlessPaid("Miscast", "{3}")(ctx.Game, item)
		},
	})
}
