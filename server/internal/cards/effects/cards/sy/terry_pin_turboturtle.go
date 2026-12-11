package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Terry Pin, Turboturtle — Legendary Creature — Turtle Athlete {2}{U}{R},
// 4/3 (Mystery Booster 2 playtest card, S82 #5465):
//
//	Flash
//	Haste
//	You may ignore the words "Activate only as a sorcery" while
//	activating abilities.
//
// The third line is one Spec.ActivationTimings statement,
// SorceryWordsIgnored: every activated ability its controller activates
// whose window is CR 602.5d's printed clause (including the keyword
// abilities whose rules expand to those words) may be activated at
// instant speed. Loyalty abilities keep CR 606.3's window, which is a
// rule and not words on a card. A mana ability that prints the words
// (Grinning Ignus) asks game.SorceryWordsIgnoredForEffect.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "25797228-948e-450b-ad4b-2e33c3a69b73",
		Name:            "Terry Pin, Turboturtle",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "haste"},
		ActivationTimings: []game.ActivationTiming{
			effects.SorceryWordsIgnored(`You may ignore the words "Activate only as a sorcery" while activating abilities.`),
		},
	})
}
