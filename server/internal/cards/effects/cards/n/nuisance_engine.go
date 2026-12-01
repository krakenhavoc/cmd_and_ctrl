package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nuisance Engine — Artifact {3} (Mirrodin, #5606):
//
//	"{2}, {T}: Create a 0/1 colorless Pest artifact creature token."
//
// The token is the table's 0/1 colorless Pest artifact (no token card was
// printed for it; the oracle text is the template). It is a plain Pest: this
// is not the 1/1 black and green Pest that gains life when it dies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "288afdb9-708d-4a52-991a-e1b07f62ee99",
		Name:         "Nuisance Engine",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Create a 0/1 colorless Pest artifact creature token.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("0/1 colorless Pest artifact"), N: 1}),
		}},
	})
}
