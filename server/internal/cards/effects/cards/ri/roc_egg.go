package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Roc Egg — Creature — Bird Egg {2}{W}, 0/3 (Magic 2011, #5579):
//
//	"Defender
//	 When this creature dies, create a 3/3 white Bird creature token with
//	 flying."
//
// Defender is the printed keyword. The dies trigger is Dwarven Castle
// Guard's token trigger with the 3/3 flying Bird, made for the Egg's
// controller as it died.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "16dfd80a-9847-45b8-954f-2af9b7cfa21d",
		Name:            "Roc Egg",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered: []game.TriggeredAbility{
			// #8834: the 3/3 flier it leaves is declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Roc Egg — create a 3/3 white Bird creature token with flying",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("3/3 white Bird with flying"), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 3, CreatureTokenToughness: 3, CreatureTokenKeywords: "flying"}),
		},
	})
}
