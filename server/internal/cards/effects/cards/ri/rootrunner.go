package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rootrunner — Creature — Spirit {2}{G}{G}, 3/3 (Champions of Kamigawa, #5603):
//
//	"{G}{G}, Sacrifice this creature: Put target land on top of its owner's library.
//	 Soulshift 3"
//
// The sacrifice is a cost; the land goes to the top of its owner's library
// (Aethertow's tuck) if it is still a legal target.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9c83c32e-798e-40aa-9bb6-6ef5500d273b",
		Name:         "Rootrunner",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Soulshift(3, "Rootrunner")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}, Sacrifice this creature: Put target land on top of its owner's library.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost:    effects.Plus(effects.ManaCost("{G}{G}"), effects.SacrificeThis()),
			Targets: effects.TargetPermanent("target land", effects.Land()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PutTargetOnTopOfOwnersLibrary(item, effects.NewContext(g, item))
			},
		}},
	})
}
