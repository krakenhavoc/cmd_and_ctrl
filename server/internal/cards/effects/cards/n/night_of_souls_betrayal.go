package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Night of Souls' Betrayal — Legendary Enchantment {2}{B}{B} (Champions of
// Kamigawa, S82 OLD gap batch d114, #5603):
//
//	"All creatures get -1/-1."
//
// A symmetrical layer 7c static over every creature on the battlefield, the
// enchantment's controller's included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "916bd025-c44f-49c9-8d76-4b7b2f9a8ba3",
		Name:         "Night of Souls' Betrayal",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 1}},
		Static: []game.StaticAbility{
			effects.B16Anthem(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, -1, -1),
		},
	})
}
