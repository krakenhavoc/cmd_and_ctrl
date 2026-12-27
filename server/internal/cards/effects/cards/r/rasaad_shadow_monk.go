package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rasaad, Shadow Monk — Legendary Creature — Human Monk {2}{W}{B}, 4/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f088, #6479):
//
//	"When Rasaad, Shadow Monk dies, create a 4/1 black Skeleton creature token with menace."
//
// A dies trigger (WhenThisDies) that makes the table's 4/1 black Skeleton with menace.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7541dd66-9e3b-41ae-ad79-ba1b850fed26",
		Name:         "Rasaad, Shadow Monk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8834: the 4/1 it leaves is declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Rasaad, Shadow Monk — create a 4/1 black Skeleton creature token with menace",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("4/1 black Skeleton with menace"), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 4, CreatureTokenToughness: 1, CreatureTokenKeywords: "menace"}),
		},
	})
}
