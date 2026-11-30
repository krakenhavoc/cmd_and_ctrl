package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Boris Devilboon — Legendary Creature — Zombie Wizard {3}{B}{R}, 2/2 (Legends,
// S82 OLD b865, #5639):
//
//	"{2}{B}{R}, {T}: Create a 1/1 black and red Demon creature token named
//	 Minor Demon."
//
// The token row follows the oracle text; no token card was printed for it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "913aed6d-60c3-4d08-baf8-359e2c41a797",
		Name:         "Boris Devilboon",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{B}{R}, {T}: Create a 1/1 black and red Demon creature token named Minor Demon.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.Plus(effects.ManaCost("{2}{B}{R}"), effects.TapCost()),
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 black and red Demon named Minor Demon"), N: 1}),
		}},
	})
}
