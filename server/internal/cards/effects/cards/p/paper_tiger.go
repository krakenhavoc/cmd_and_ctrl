package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Paper Tiger — Artifact Creature — Cat {4}, 4/3 (Unsanctioned, gap7 f048,
// #6479):
//
//	"Creatures named Rock Lobster can't attack or block."
//
// A layer 6 restriction on every creature whose name, after layer 3, is Rock
// Lobster (CR 612.8: a copy or a name change decides it), whoever controls it.
// Paper Tiger itself is unaffected.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8e409d83-b63d-48e8-b55a-2a2d364a7a0f",
		Name:         "Paper Tiger",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Creatures named Rock Lobster can't attack or block.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target != nil && target.IsCreature()
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				if game.CharacteristicHasName(*c, "Rock Lobster") {
					c.Restrictions |= game.CantAttackOrBlock
				}
			},
		}},
	})
}
