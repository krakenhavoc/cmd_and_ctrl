package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phantatog — Creature — Atog {1}{W}{U}, 1/2 (Odyssey, S82 gap batch d018,
// #5613):
//
//	"Sacrifice an enchantment: This creature gets +1/+1 until end of turn.
//	 Discard a card: This creature gets +1/+1 until end of turn."
//
// Two free activations, each its own +1/+1 until end of turn (Atog's shape).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "edaff13c-1a07-4fcf-8b31-ed5acba207c5",
		Name:         "Phantatog",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Sacrifice an enchantment: This creature gets +1/+1 until end of turn.",
				Cost:    effects.SacrificeN(1, "an enchantment", effects.Enchantment()),
				Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerSacOutlet, Pump: &game.Pump{Power: 1, Toughness: 1}},
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Phantatog — +1/+1"),
			},
			{
				Label:   "Discard a card: This creature gets +1/+1 until end of turn.",
				Cost:    effects.DiscardACard(),
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Phantatog — +1/+1"),
			},
		},
	})
}
