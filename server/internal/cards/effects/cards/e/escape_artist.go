package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Escape Artist — Creature — Human Wizard {1}{U}, 1/1 (Odyssey, S82 gap batch
// d014, #5613):
//
//	"This creature can't be blocked.
//	 {U}, Discard a card: Return this creature to its owner's hand."
//
// Blighted Agent's can't-be-blocked bit on the creature itself, and a bounce
// of the source with a discard cost. A creature that has left the battlefield,
// or has left and come back as a new object (CR 400.7), is not returned.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "74f4d505-e114-47be-be27-a7949e8abdc7",
		Name:         "Escape Artist",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, Discard a card: Return this creature to its owner's hand.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.DiscardACard()),
			Effect:  effects.ReturnThisPermanentToOwnersHand,
		}},
	})
}
