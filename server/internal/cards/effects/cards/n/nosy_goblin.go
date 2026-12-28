package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nosy Goblin — Creature — Goblin {2}{R}, 2/1 (Onslaught, S82 gap batch d048,
// #5610):
//
//	"{T}, Sacrifice this creature: Destroy target face-down creature."
//
// A face-down permanent is a 2/2 creature (CR 708.2), so the target is any face-down
// creature on the battlefield, read when the ability is announced and again as it
// resolves (CR 608.2b): one turned face up in response is no longer a legal target
// and survives.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7bca544e-08d8-4e83-aa30-c7201a649a66",
		Name:         "Nosy Goblin",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this creature: Destroy target face-down creature.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target face-down creature", effects.FaceDown()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DestroyTheTargetPermanent(item, effects.NewContext(g, item))
			},
		}},
	})
}
