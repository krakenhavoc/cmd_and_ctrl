package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Voidmage Apprentice — Creature — Human Wizard {1}{U}, 1/1 (Legions, #5609):
//
//	"Morph {2}{U}{U}
//	 When this creature is turned face up, counter target spell."
//
// Silumgar Spell-Eater's turned-face-up trigger with Counterspell's counter
// and no payment. Face down it has no text (CR 708.2a), so the trigger comes
// with the turn face up (CR 708.8).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "980939db-d867-4c16-a288-52f6528f2376",
		Name:             "Voidmage Apprentice",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{U}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisIsTurnedFaceUp("Voidmage Apprentice — counter target spell",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CounterTheTargetSpell(item, effects.NewContext(g, item))
				}), effects.TargetSpell("target spell")),
				game.Purpose{Answers: game.AnswerRemove}),
		},
	})
}
