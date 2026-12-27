package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Squelch — Instant {1}{U} (Champions of Kamigawa, #5603):
//
//	"Counter target activated ability. (Mana abilities can't be targeted.)
//	 Draw a card."
//
// Bind's body, shared (OldD119CounterActivatedAbilityThenDraw).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b8fe20ee-d52d-4494-acf4-202808a2a22d",
		Name:         "Squelch",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Targets: effects.AbilityOnStack("target activated ability", func(_ *game.Game, _ uuid.UUID, item *game.StackItem) bool {
			return item.Kind == game.StackItemActivated
		}),
		OnResolve: effects.OldD119CounterActivatedAbilityThenDraw,
	})
}
