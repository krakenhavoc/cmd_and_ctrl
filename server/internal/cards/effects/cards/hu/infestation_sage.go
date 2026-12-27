package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Infestation Sage — Creature — Elf Warlock {B}, 1/1 (Foundations, #4465):
//
//	"When this creature dies, create a 1/1 black and green Insect
//	 creature token with flying."
//
// Common Crook's dies trigger with The Swarmweaver's Insect from the
// token table. The token is created under the Sage's controller as it
// last existed (CR 603.10a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d398dca3-f3a5-44c9-998f-b4fce9e5c2bf",
		Name:         "Infestation Sage",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8834: the Insect it leaves, declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Infestation Sage — create a 1/1 black and green Insect creature token with flying",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 black and green Insect with flying"), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying"}),
		},
	})
}
