package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planar Guide — Creature — Human Cleric {W}, 1/1 (Legions, S82 OLD gap batch
// d035, #5609):
//
//	"{3}{W}, Exile this creature: Exile all creatures. At the beginning of the
//	 next end step, return those cards to the battlefield under their owners'
//	 control."
//
// The Guide is exiled as a cost, so it is not among the creatures exiled as the
// ability resolves and does not return. Every other creature on the battlefield,
// any player's, is exiled together and returned together at the next end step
// as a new object (CR 400.7); a token ceases to exist (CR 111.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "75701981-b9fc-471f-a97f-e897bb3dfb77",
		Name:         "Planar Guide",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{W}, Exile this creature: Exile all creatures. At the beginning of the next end step, return those cards to the battlefield under their owners' control.",
			Cost:    effects.Plus(effects.ManaCost("{3}{W}"), effects.ExileThis()),
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Effect:  effects.OldD035PlanarGuide,
		}},
	})
}
