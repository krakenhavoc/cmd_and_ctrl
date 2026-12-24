package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Conservator — Artifact {4} (Limited Edition Alpha, S82 OLD b899, #5642):
//
//	"{3}, {T}: Prevent the next 2 damage that would be dealt to you this turn."
//
// Esper Battlemage's shield on its controller, paid with {3} and a tap.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1940e56d-0972-4ca4-946c-bbd42dde1dcb",
		Name:         "Conservator",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Prevent the next 2 damage that would be dealt to you this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent, PreventsOnlyDamageToYou: true},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PreventNextDamage{Target: item.Controller, Amount: 2, Label: "Conservator: prevent the next 2 damage"}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
