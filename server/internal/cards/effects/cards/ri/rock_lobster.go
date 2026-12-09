package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rock Lobster — Artifact Creature — Lobster {4}, 4/3 (Unsanctioned, S82 gap
// batch f049, #6479):
//
//	"Creatures named Scissors Lizard can't attack or block."
//
// A layer-6 static on every creature, anyone's, whose name is exactly
// "Scissors Lizard" (CR 508.1c, 509.1b), Katabatic Winds's shape with a name
// test in place of a keyword.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ebed673b-c332-4afa-b9ad-31ff9da5839b",
		Name:         "Rock Lobster",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Creatures named Scissors Lizard can't attack or block.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && game.PermanentHasName(*target, "Scissors Lizard")
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Restrictions |= game.CantAttack | game.CantBlock
			},
		}},
	})
}
