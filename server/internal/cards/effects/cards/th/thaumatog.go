package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thaumatog — Creature — Atog {1}{G}{W}, 1/2 (Odyssey, #5613):
//
//	"Sacrifice a land: This creature gets +1/+1 until end of turn.
//	 Sacrifice an enchantment: This creature gets +1/+1 until end of turn."
//
// Atog's pump twice: each ability's only cost is one permanent of the stated type
// the controller picks at announce, and each activation is its own +1/+1.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9845fb27-3a1e-4cad-b30b-2c7a9dbb6209",
		Name:         "Thaumatog",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Sacrifice a land: This creature gets +1/+1 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
				Cost:    effects.SacrificeN(1, "a land", effects.Land()),
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Thaumatog — +1/+1"),
			},
			{
				Label:   "Sacrifice an enchantment: This creature gets +1/+1 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerSacOutlet, Pump: &game.Pump{Power: 1, Toughness: 1}},
				Cost:    effects.SacrificeN(1, "an enchantment", effects.Enchantment()),
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Thaumatog — +1/+1"),
			},
		},
	})
}
