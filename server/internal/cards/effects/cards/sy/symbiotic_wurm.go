package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Symbiotic Wurm — Creature — Wurm {5}{G}{G}{G}, 7/7 (Commander 2011, S82 OLD
// gap batch c019, #5574):
//
//	"When this creature dies, create seven 1/1 green Insect creature tokens."
//
// Beskir Shieldmate's dies trigger with seven Insects: the tokens are made
// under the Wurm's controller as it died (CR 603.10a, last-known information),
// whether or not the Wurm is still in the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "99e3b8ee-29e3-41de-af31-a4e8800c4619",
		Name:         "Symbiotic Wurm",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8834: the seven 1/1s it leaves are declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Symbiotic Wurm — create seven 1/1 green Insect creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Insect"), N: 7})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 7, CreatureTokens: 7, CreatureTokenPower: 1, CreatureTokenToughness: 1}),
		},
	})
}
