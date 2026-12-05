package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Distracted Botanist — Creature — Frog Druid {1}{B}{G}, 3/2 (Alchemy:
// Secrets of Strixhaven, S82 GAP7 f130, #6479):
//
//	"Deathtouch
//	 Lifelink
//	 When this creature dies, permanent cards in your graveyard perpetually
//	 gain 'When this permanent enters, you draw a card and gain 1 life.'"
//
// The gained ability is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04) to every permanent card in the controller's graveyard as
// the trigger resolves, the dead Botanist included if it is still there. It is
// each card's own enters trigger from then on.
//
// No simplification.
func init() {
	const key = "distracted-botanist/draw-and-gain-on-enter"
	effects.Register(effects.Spec{
		OracleID:        "c32fb920-81e9-4020-8a05-cf028df2a7af",
		Name:            "Distracted Botanist",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch", "lifelink"},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisEnters("This permanent — you draw a card and gain 1 life", effects.Do(effects.DrawCards{N: 1}, effects.GainLife{Amount: 1})),
			},
			Text: "When this permanent enters, you draw a card and gain 1 life.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Distracted Botanist — permanent cards in your graveyard perpetually gain \"When this permanent enters, you draw a card and gain 1 life.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.Gap7F128YourCardsInZones(g, item.Controller, effects.IsPermanentCard, false, false, true)
					return effects.Gap7F128PerpetuallyEach(ctx, ids, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
