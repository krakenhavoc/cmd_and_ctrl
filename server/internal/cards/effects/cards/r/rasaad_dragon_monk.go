package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rasaad, Dragon Monk — Legendary Creature — Human Monk {2}{W}{U}, 4/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f088, #6479):
//
//	"When Rasaad, Dragon Monk dies, create two 1/1 blue Faerie Dragon creature tokens with flying."
//
// A dies trigger (WhenThisDies) that makes two of the table's 1/1 blue Faerie Dragons with flying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7ed379b5-a388-45de-ba6c-ea53da42d79c",
		Name:         "Rasaad, Dragon Monk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8834: the two 1/1 fliers it leaves are declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Rasaad, Dragon Monk — create two 1/1 blue Faerie Dragon creature tokens with flying",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 blue Faerie Dragon with flying"), N: 2})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 2, CreatureTokens: 2, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying"}),
		},
	})
}
