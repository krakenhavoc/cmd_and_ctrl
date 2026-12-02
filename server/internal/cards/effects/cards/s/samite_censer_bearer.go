package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Samite Censer-Bearer — Creature — Human Rebel Cleric {W}, 1/1 (Future
// Sight, #5594):
//
//	"{W}, Sacrifice this creature: Prevent the next 1 damage that would be
//	 dealt to each creature you control this turn."
//
// The sacrifice is a cost (CR 602.2b). On resolution a one-damage prevention
// shield (CR 615.7) goes on each creature its controller has then, the
// Censer-Bearer itself gone; each shield is pinned to its creature and lasts
// the turn. A creature that arrives later is not shielded (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e980e565-2612-467e-aff1-e0a9ec1b80e9",
		Name:         "Samite Censer-Bearer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}, Sacrifice this creature: Prevent the next 1 damage that would be dealt to each creature you control this turn.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{W}"), effects.SacrificeThis()),
			Effect:  effects.OldD090YourCreaturesEachPreventNext(1, "Samite Censer-Bearer — prevent the next 1 damage"),
		}},
	})
}
