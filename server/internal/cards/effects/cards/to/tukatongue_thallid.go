package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tukatongue Thallid — Creature — Fungus {G}, 1/1 (Foundations Jumpstart):
//
//	"When this creature dies, create a 1/1 green Saproling creature token."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c7dbd008-e941-497e-8305-80c53b1dffe2",
		Name:         "Tukatongue Thallid",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8834: the 1/1 it leaves is declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Tukatongue Thallid — create a 1/1 green Saproling creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Saproling"), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1}),
		},
	})
}
