package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Johnny, Combo Player — Legendary Creature — Human Gamer {2}{U}{U}, 1/1
// (Unsanctioned, gap7 f048, #6479):
//
//	"{4}: Search your library for a card, put that card into your hand, then
//	 shuffle."
//
// Ring of Three Wishes' tutor with a mana cost and no limit.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "868b1a2a-7f6a-4f2c-9d1c-0b632c1ab324",
		Name:         "Johnny, Combo Player",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}: Search your library for a card, put that card into your hand, then shuffle.",
			Cost:    effects.ManaCost("{4}"),
			Purpose: game.Purpose{Tutors: 1, Answers: game.AnswerValue},
			Effect:  effects.RingOfThreeWishesTutor,
		}},
	})
}
