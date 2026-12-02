package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stalking Bloodsucker — Creature — Vampire {4}{B}{B}, 4/4 (Odyssey, #5613):
//
//	"Flying
//	 {1}{B}, Discard a card: This creature gets +2/+2 until end of turn."
//
// Printed flying, and a pump whose cost is {1}{B} plus a card the controller
// picks to discard as it is announced. Each activation is its own +2/+2.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5ed1f550-b558-4e4b-ae89-9e19df035c81",
		Name:            "Stalking Bloodsucker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{B}, Discard a card: This creature gets +2/+2 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 2, Toughness: 2}},
			Cost:    effects.Plus(effects.ManaCost("{1}{B}"), effects.DiscardACard()),
			Effect:  effects.ThisGetsUntilEndOfTurn(2, 2, "Stalking Bloodsucker — +2/+2"),
		}},
	})
}
