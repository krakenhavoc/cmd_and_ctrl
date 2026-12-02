package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aven Trooper — Creature — Bird Soldier {3}{W}, 1/1 (Torment, S82 gap d001,
// #5612):
//
//	"Flying
//	 {2}{W}, Discard a card: This creature gets +1/+2 until end of turn."
//
// Hell Mongrel's discard-for-pump with a mana cost added.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "258073aa-6500-46a2-a5e5-22378b14260b",
		Name:            "Aven Trooper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{W}, Discard a card: This creature gets +1/+2 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.Plus(effects.ManaCost("{2}{W}"), effects.DiscardACard()),
			Effect:  effects.ThisGetsUntilEndOfTurn(1, 2, "Aven Trooper — +1/+2 until end of turn"),
		}},
	})
}
