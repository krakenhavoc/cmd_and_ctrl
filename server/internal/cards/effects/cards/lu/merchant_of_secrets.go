package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Merchant of Secrets — Creature — Human Wizard {2}{U}, 1/1 (Commander 2017,
// S82 gap batch c009, #5533):
//
//	"When this creature enters, draw a card."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f6aebd42-0150-4741-84c2-4c85893640e9",
		Name:         "Merchant of Secrets",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Merchant of Secrets — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
