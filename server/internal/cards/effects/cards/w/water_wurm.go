package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Water Wurm — Creature — Wurm {U}, 1/1 (The Dark, S82 OLD b859, #5638):
//
//	"This creature gets +0/+1 as long as an opponent controls an Island."
//
// A layer 7c modify rechecked whenever the layers are recomputed (CR 613.4c), so it comes and goes with
// the opponent's Islands. An Island is a land with the subtype, read through the layered view; any one
// opponent still in the game controlling one is enough.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cfa373c4-6e42-4cf3-94a4-841f2824603e",
		Name:         "Water Wurm",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:    "This creature gets +0/+1 as long as an opponent controls an Island.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && effects.OldB828OpponentControlsA(g, source, effects.Subtype("Island"))
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Toughness++
			},
		}},
	})
}
