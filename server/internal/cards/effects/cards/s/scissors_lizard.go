package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scissors Lizard — Artifact Creature — Lizard {4}, 4/3 (Unsanctioned, gap7 f279,
// #6479):
//
//	"Creatures named Paper Tiger can't attack or block."
//
// A layer 6 restriction on every creature whose name, after layer 3, is Paper
// Tiger (CR 612.8: a copy or a name change decides it), whoever controls it.
// Scissors Lizard itself is unaffected.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c0bb1f84-41b6-4465-93aa-089fc1645527",
		Name:         "Scissors Lizard",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Creatures named Paper Tiger can't attack or block.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target != nil && target.IsCreature()
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				if game.CharacteristicHasName(*c, "Paper Tiger") {
					c.Restrictions |= game.CantAttackOrBlock
				}
			},
		}},
	})
}
