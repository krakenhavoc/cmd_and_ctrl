package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sliver Queen, Brood Mother — Vanguard (Vanguard, hand +0, life +8):
//
//	"{3}: Create a 1/1 colorless Sliver creature token."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2c3b4dfb-8e5d-497f-b681-a86192314edc",
		Name:         "Sliver Queen, Brood Mother",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Create a 1/1 colorless Sliver creature token.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, Tokens: 1, CreatureTokens: 1},
			Cost:    effects.ManaCost("{3}"),
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Sliver"), N: 1}),
		}},
	})
}
