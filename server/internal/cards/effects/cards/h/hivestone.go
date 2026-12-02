package cardsh

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hivestone — Artifact {2} (Time Spiral, S82 OLD gap batch d096, #5596):
//
//	"Creatures you control are Slivers in addition to their other creature
//	 types."
//
// Leyline of Transformation's layer 4 type grant over the creatures its
// controller controls on the battlefield (TribeFilter{YoursOnly}.Matches with no
// tribe named matches every creature), adding Sliver and keeping the types they
// have (CR 205.3m, 613.1d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "72aeed80-653b-4c53-ba65-a339aad14b9a",
		Name:         "Hivestone",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Creatures you control are Slivers in addition to their other creature types.",
			Layer:     game.Layer4Type,
			AppliesTo: effects.TribeFilter{YoursOnly: true}.Matches,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				if !slices.Contains(c.Subtypes, "Sliver") {
					c.Subtypes = append(c.Subtypes, "Sliver")
				}
			},
		}},
	})
}
