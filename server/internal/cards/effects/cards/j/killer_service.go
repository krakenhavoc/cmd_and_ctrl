package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Killer Service — Enchantment {2}{G} (Murders at Karlov Manor Commander,
// #5368):
//
//	"When this enchantment enters, create a number of Food tokens equal
//	 to the number of opponents you have. ...
//	 At the beginning of your end step, you may pay {2} and sacrifice a
//	 token. If you do, create a 4/4 green Rhino Warrior creature token."
//
// The pay-and-sacrifice is offered only with a token to sacrifice.
//
// The end-step row declares its Rhino for the bot (#8070's
// fires: your_end_step token shape): one 4/4 at each of its controller's
// end steps. Without it the card was priced as a bare enchantment and was
// never cast in 36 offers over two games (judged116). The {2} and the
// token it costs are not declared; the Foods the card makes are the first
// three tokens it eats.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0f30f32f-3c4c-4f73-8b2a-82045a40bda9",
		Name:         "Killer Service",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Killer Service — create a Food token for each opponent",
				effects.Do(effects.CreateTokensForEach{Template: effects.FoodToken(), Name: "opponent you have",
					Read: game.FootprintCondOpponents, Count: effects.OpponentCount})),
			effects.TriggerWithPurpose(effects.AtYourEndStep("Killer Service — you may pay {2} and sacrifice a token to create a 4/4 Rhino Warrior", effects.Cmdr2S18KillerServiceOffer),
				game.Purpose{Fires: game.FiresYourEndStep, Tokens: 1, CreatureTokens: 1,
					CreatureTokenPower: 4, CreatureTokenToughness: 4}),
		},
	})
}
