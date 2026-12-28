package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Balshan Griffin — Creature — Griffin {3}{U}{U}, 3/2 (Odyssey, S82 gap batch
// d010, #5613):
//
//	"Flying
//	 {1}{U}, Discard a card: Return this creature to its owner's hand."
//
// The discard is part of the cost (CR 602.2b); the bounce does nothing if the
// Griffin is no longer the same object on the battlefield (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0ef74c49-0825-4201-b23b-dc6c6bbadacb",
		Name:            "Balshan Griffin",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}, Discard a card: Return this creature to its owner's hand.",
			Cost:    effects.Plus(effects.ManaCost("{1}{U}"), effects.DiscardACard()),
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Effect:  effects.ReturnThisPermanentToOwnersHand,
		}},
	})
}
