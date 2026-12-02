package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cursed Ronin — Creature — Human Samurai {3}{B}, 1/1 (Champions of Kamigawa,
// S82 #5603):
//
//	"Bushido 1
//	 {B}: This creature gets +1/+1 until end of turn."
//
// Bushido is the shared keyword body; the pump is the ordinary self pump
// (Rust Monster's ThisGetsUntilEndOfTurn), repeatable.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23e98711-0b3f-446d-abcc-9b0378178feb",
		Name:         "Cursed Ronin",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Bushido(1, "Cursed Ronin")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}: This creature gets +1/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
			Cost:    effects.ManaCost("{B}"),
			Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Cursed Ronin — +1/+1"),
		}},
	})
}
