package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Picker — Creature — Goblin {1}{R}, 2/2 (Dominaria United):
//
//	"{R}, {T}, Discard a card: Draw a card."
//
// A looter whose discard is a cost (CR 118.8), paid before the draw, so a
// player with no card to discard cannot activate it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "efc0aa25-9ac2-4a25-956c-fff39ef536be",
		Name:         "Goblin Picker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}, {T}, Discard a card: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{R}"), effects.TapCost(), effects.DiscardACard()),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}
