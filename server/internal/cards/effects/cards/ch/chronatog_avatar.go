package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chronatog Avatar — Vanguard (MTGO Vanguard, hand -1, life +1):
//
//	"You have no maximum hand size.
//	 {0}: Draw three cards. You skip your next turn. Activate only once
//	 each turn."
//
// A static and an activated ability of a vanguard (CR 902.7, ADR 0232).
// The draw and the skip are separate instructions (CR 614.10); "once each
// turn" counts activations (CR 602.1b). No simplification.
func init() {
	const label = "{0}: Draw three cards. You skip your next turn. Activate only once each turn."
	effects.Register(effects.Spec{
		OracleID:      "e106a9f6-8df7-429e-a1ae-e3f3ae1520a3",
		Name:          "Chronatog Avatar",
		Completeness:  effects.CompletenessFull,
		NoMaxHandSize: true,
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Zones:     effects.VanguardZone,
			Purpose:   game.Purpose{Draws: 3, SkipsTurns: 1, Answers: game.AnswerValue},
			Cost:      effects.ManaCost("{0}"),
			Condition: effects.OncePerTurnActivation(label),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.DrawCards{Player: item.Controller, N: 3}).Apply(ctx); err != nil {
					return err
				}
				return effects.SkipYourNextTurns{}.Apply(ctx)
			},
		}},
	})
}
