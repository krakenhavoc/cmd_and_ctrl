package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aven Flock — Creature — Bird Soldier {4}{W} 2/3 (Eighth Edition, #5607):
//
//	"Flying
//	 {W}: This creature gets +0/+1 until end of turn."
//
// Activatable any number of times, each its own +0/+1 (CR 611.2c); it does
// nothing if the Flock has left the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fcf0bb85-bca9-4f4c-b954-ca3bc5f91dd8",
		Name:            "Aven Flock",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}: This creature gets +0/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 0, Toughness: 1}},
			Cost:    effects.ManaCost("{W}"),
			Effect:  effects.ThisGetsUntilEndOfTurn(0, 1, "Aven Flock — +0/+1 until end of turn"),
		}},
	})
}
