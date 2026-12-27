package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Numai Outcast — Creature — Human Samurai {3}{B}, 1/1 (Champions of Kamigawa,
// S82 OLD gap batch d115, #5603):
//
//	"Bushido 2
//	 {B}, Pay 5 life: Regenerate this creature."
//
// Bushido 2 is the shared keyword trigger (CR 702.45a). The regeneration is
// Albino Troll's shield with a life payment as part of the cost (CR 118.4, 701.19a):
// the 5 life is paid whether or not the shield is ever used, and can't be paid
// with less than 5 life.
//
// No simplification.
func init() {
	const name = "Numai Outcast"
	effects.Register(effects.Spec{
		OracleID:     "0319a50f-cbcd-45ab-9630-9e9f1498d23d",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Bushido(2, name)},
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}, Pay 5 life: Regenerate this creature.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    effects.Plus(effects.ManaCost("{B}"), effects.PayLife(5)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.Regenerate{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
