package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Amugaba — Creature — Illusion {5}{U}{U}, 6/6 (Odyssey, S82 gap batch d009, #5613):
//
//	"Flying
//	 {2}{U}, Discard a card: Return this creature to its owner's hand."
//
// The discard is part of the cost (CR 602.2b). The bounce does nothing if
// Amugaba is no longer the same object on the battlefield (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "73a1552e-bbfa-445e-8306-b347354c0364",
		Name:            "Amugaba",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}, Discard a card: Return this creature to its owner's hand.",
			Cost:    effects.Plus(effects.ManaCost("{2}{U}"), effects.DiscardACard()),
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Effect:  effects.ReturnThisPermanentToOwnersHand,
		}},
	})
}
