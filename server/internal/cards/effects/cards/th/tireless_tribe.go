package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tireless Tribe — Creature — Human Nomad {W}, 1/1 (Odyssey, #5613):
//
//	"Discard a card: This creature gets +0/+4 until end of turn."
//
// A pump whose only cost is a card the controller picks to discard as it is
// announced; each activation is its own +0/+4.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5dfbcdb4-d2ad-477d-b37d-db4725410b27",
		Name:         "Tireless Tribe",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Discard a card: This creature gets +0/+4 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 0, Toughness: 4}},
			Cost:    effects.DiscardACard(),
			Effect:  effects.ThisGetsUntilEndOfTurn(0, 4, "Tireless Tribe — +0/+4"),
		}},
	})
}
