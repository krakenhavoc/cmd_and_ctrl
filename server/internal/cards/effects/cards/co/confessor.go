package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Confessor — Creature — Human Cleric {W}, 1/1 (Odyssey, S82 gap batch d012,
// #5613):
//
//	"Whenever a player discards a card, you may gain 1 life."
//
// Every discard by any player, one trigger per card; the "you may" is asked as
// the trigger goes on the stack, and the life goes to Confessor's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b78973fa-a4cb-4927-8a75-6b1c963c1c0c",
		Name:         "Confessor",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{LifeGain: 1, Answers: game.AnswerValue},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventDiscardCard, effects.AnyPlayer, "Confessor — you may gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
				"Confessor — gain 1 life?"),
		},
	})
}
