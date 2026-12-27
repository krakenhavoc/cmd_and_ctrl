package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rasaad, Warrior Monk — Legendary Creature — Human Monk {2}{R}{W}, 4/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f088, #6479):
//
//	"When Rasaad, Warrior Monk dies, create three 1/1 white Soldier creature tokens."
//
// A dies trigger (WhenThisDies) that makes three of the table's 1/1 white Soldiers for its last controller (CR 603.10a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "367cc766-9380-4f02-b626-cf2224f2ed85",
		Name:         "Rasaad, Warrior Monk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8834: the three 1/1s it leaves are declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Rasaad, Warrior Monk — create three 1/1 white Soldier creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Soldier"), N: 3})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 3, CreatureTokens: 3, CreatureTokenPower: 1, CreatureTokenToughness: 1}),
		},
	})
}
