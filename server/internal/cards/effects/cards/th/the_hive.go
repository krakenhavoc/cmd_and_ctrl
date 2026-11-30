package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Hive — Artifact {5} (Limited Edition Alpha, S82 OLD b899, #5642):
//
//	"{5}, {T}: Create a 1/1 colorless Insect artifact creature token with
//	 flying named Wasp."
//
// One token row, Wasp, printed as an artifact creature Insect with flying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "87a77482-f286-4fb1-b179-85b2095bb768",
		Name:         "The Hive",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}, {T}: Create a 1/1 colorless Insect artifact creature token with flying named Wasp.",
			Purpose: game.Purpose{Tokens: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{5}"), effects.TapCost()),
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Wasp Insect artifact with flying"), N: 1}),
		}},
	})
}
