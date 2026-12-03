package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cat Oven — Artifact {1} (Unknown Event, S82 gap7 f053, #6479):
//
//	"When Cat Oven enters the battlefield, create a Food token.
//	 {T}, Sacrifice a Food: Create a 1/1 black Cat creature token. Each
//	 opponent loses 1 life and you gain 1 life."
//
// Any Food you control pays, a token or not (Bog Naughty's cost).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6b30e368-a22b-46c8-8b81-8b2bf1718e1f",
		Name:         "Cat Oven",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Cat Oven — create a Food token", effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice a Food: Create a 1/1 black Cat creature token. Each opponent loses 1 life and you gain 1 life.",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
			Cost:    game.AbilityCost{Tap: true, SacrificeOther: effects.SacrificeSpec("a Food", effects.HasSubtype("Food"))},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.CreateToken{Template: effects.TokenCard("1/1 black Cat"), N: 1}).Apply(ctx); err != nil {
					return err
				}
				return effects.DrainEachOpponent(g, item)
			},
		}},
	})
}
