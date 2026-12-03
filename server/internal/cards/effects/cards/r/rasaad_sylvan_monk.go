package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rasaad, Sylvan Monk — Legendary Creature — Human Monk {2}{G}{W}, 4/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f088, #6479):
//
//	"When Rasaad, Sylvan Monk dies, create two 2/2 green Boar creature tokens."
//
// A dies trigger (WhenThisDies) that makes two of the table's 2/2 green Boars.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9fab24cb-98a4-442b-86cf-d3e75cad77fd",
		Name:         "Rasaad, Sylvan Monk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Rasaad, Sylvan Monk — create two 2/2 green Boar creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 green Boar"), N: 2})),
		},
	})
}
