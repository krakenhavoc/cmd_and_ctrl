package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Avenger of Zendikar — Creature — Elemental {5}{G}{G}, 5/5 (EDHREC
// rank 290):
//
//	"When this creature enters, create a 0/1 green Plant creature
//	 token for each land you control.
//	 Landfall — Whenever a land you control enters, you may put a
//	 +1/+1 counter on each Plant creature you control."
//
// Green's seven-mana army in a can. Two triggers, both real:
//
//   - The ETB counts the lands its controller controls at
//     resolution and makes that many Plants — so a land that entered
//     in response counts, as printed.
//   - Landfall is an ETB-filtered trigger with a "you may" prompt;
//     on yes, every creature with the Plant subtype the controller
//     controls (post-layer subtype, so any Plant, not just the
//     Avenger's own) gets a +1/+1 counter. Not targeted, so hexproof
//     and the like never matter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4ba5b3f6-503b-43e6-b66e-4f8c55cffed7",
		Name:         "Avenger of Zendikar",
		Completeness: effects.CompletenessFull,
		// #8079: the enters Plants, one 0/1 for each land you control,
		// declared for a bot's price (the card's purpose is a
		// permanent's enters effect).
		Purpose: game.Purpose{TokensCounted: game.TokenCountLandsYouControl, CreatureTokenPower: 0, CreatureTokenToughness: 1},
		Triggered: []game.TriggeredAbility{
			// #8475: a Do of footprinted steps, so a batch beside it asks
			// only when the order can show (ADR 0018).
			effects.WhenThisEnters("Avenger of Zendikar — a Plant for each land you control", effects.Do(effects.CreateTokensForEach{
				Template: effects.TokenCard("0/1 green Plant"),
				Name:     "the lands you control",
				Count: func(ctx *effects.Context) int {
					return effects.B02CountLandsControlledBy(ctx.Game, ctx.Item.Controller)
				},
			})),
			// #6658: the growth declared for a bot's price.
			effects.Optional(effects.TriggerWithPurpose(effects.Landfall("Avenger of Zendikar — +1/+1 counter on each Plant (landfall)", effects.Do(effects.CounterOnEachOfTypeYouControl{Subtype: "Plant"})), game.Purpose{LandfallPayoff: &game.LandfallPayoff{TeamCounters: 1, TeamSubtype: "Plant"}}), "Avenger of Zendikar — put a +1/+1 counter on each Plant you control?"),
		},
	})
}
