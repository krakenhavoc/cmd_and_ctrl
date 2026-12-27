package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Symbiotic Elf — Creature — Elf {3}{G}, 2/2 (Onslaught, S82, #5610):
//
//	"When this creature dies, create two 1/1 green Insect creature tokens."
//
// A dies trigger (CR 700.4) that makes two tokens at once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cfaa0d5d-d9f1-4586-a7b1-6576a58c0f1e",
		Name:         "Symbiotic Elf",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8834: the two 1/1s it leaves are declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Symbiotic Elf — create two 1/1 green Insect creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Insect"), N: 2})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 2, CreatureTokens: 2, CreatureTokenPower: 1, CreatureTokenToughness: 1}),
		},
	})
}
