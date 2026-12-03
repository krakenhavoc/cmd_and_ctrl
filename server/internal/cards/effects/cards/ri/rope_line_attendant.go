package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rope Line Attendant — Creature — Cat Citizen {G}{W}, 2/2 (Alchemy: Streets
// of New Capenna, S82 GAP7 f130, #6479):
//
//	"When this creature enters the battlefield, creature cards in your hand
//	 perpetually gain 'When this creature enters the battlefield, create a 1/1
//	 green and white Citizen creature token.'"
//
// The gained ability is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04) to each creature card in the hand as the trigger
// resolves. It is the card's own enters trigger from then on, so each time it
// enters it makes a Citizen.
//
// No simplification.
func init() {
	const key = "rope-line-attendant/citizen-on-enter"
	effects.Register(effects.Spec{
		OracleID:     "1d014d1c-4a46-4cc9-a944-06c47bbbcd08",
		Name:         "Rope Line Attendant",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisEnters("This creature — create a 1/1 green and white Citizen creature token",
					effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green and white Citizen"), N: 1})),
			},
			Text: "When this creature enters the battlefield, create a 1/1 green and white Citizen creature token.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Rope Line Attendant — creature cards in your hand perpetually gain \"When this creature enters the battlefield, create a 1/1 green and white Citizen creature token.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.Gap7F128YourCardsInZones(g, item.Controller, func(c game.Card) bool { return c.IsCreature() }, true, false, false)
					return effects.Gap7F128PerpetuallyEach(ctx, ids, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
