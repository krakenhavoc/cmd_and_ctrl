package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ghostflame Sliver — Creature — Sliver {B}{R}, 2/2 (Time Spiral, S82 OLD gap
// batch d096, #5596):
//
//	"All Slivers are colorless."
//
// A layer 5 static over every Sliver on the battlefield, whoever controls it,
// the Ghostflame Sliver included: its colours are replaced by none (CR 105.2c,
// 613.1e). A later colour-setting effect with a newer timestamp still wins
// (CR 613.7), as the layer system sorts them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cb7d65f7-003f-46db-af71-7b575c713c6b",
		Name:         "Ghostflame Sliver",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "All Slivers are colorless.",
			Layer: game.Layer5Color,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.HasSubtype(source.TextSubtype("Sliver"))
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Colors = nil
			},
		}},
	})
}
