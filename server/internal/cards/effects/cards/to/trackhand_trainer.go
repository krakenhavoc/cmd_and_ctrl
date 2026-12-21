package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Trackhand Trainer — Creature — Merfolk {U}, 1/2 (Year of Aetherdrift, Arena
// Alchemy; #6479):
//
//	"{3}{U}{U}: Draw a card.
//	 Exhaust — {U}: Conjure a card named Training Grounds onto the battlefield."
//
// Two activated abilities. The exhaust one is the engine's once-per-game
// exhaust activation (ActivatedAbility.Exhaust), and the Training Grounds enter
// the battlefield through the ordinary entry pipeline.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "28365384-2376-4b79-b49a-723ce40928c1",
		Name:         "Trackhand Trainer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{3}{U}{U}: Draw a card.",
				Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{3}{U}{U}"),
				Effect:  effects.Do(effects.DrawCards{N: 1}),
			},
			{
				Label:   "Exhaust — {U}: Conjure a card named Training Grounds onto the battlefield.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Exhaust: true,
				Cost:    effects.ManaCost("{U}"),
				Effect:  effects.Do(effects.CheckConjure("Trackhand Trainer", effects.Conjure{Names: []string{"Training Grounds"}, Zone: game.ZoneBattlefield})),
			},
		},
	})
}
