package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Museum Nightwatch — Creature — Centaur Soldier {3}{W}, 3/2 (Murders
// at Karlov Manor, #4469):
//
//	"When this creature dies, create a 2/2 white and blue Detective
//	 creature token.
//	 Disguise {1}{W} (You may cast this card face down for {3} as a 2/2
//	 creature with ward {2}. Turn it face up any time for its disguise
//	 cost.)"
//
// Person of Interest's Detective, made as it dies. A dies trigger looks
// back at the permanent as it last existed (CR 603.10a), so a
// Nightwatch that dies face down, with no text (CR 708.2a), makes
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "3891a914-e597-4126-846f-39bf8534eb92",
		Name:             "Museum Nightwatch",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Disguise("{1}{W}")},
		Triggered: []game.TriggeredAbility{
			// #8834: the Detective it leaves, declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Museum Nightwatch — create a 2/2 white and blue Detective creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 white and blue Detective"), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2}),
		},
	})
}
