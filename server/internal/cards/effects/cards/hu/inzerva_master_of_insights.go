package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Inzerva, Master of Insights — Legendary Planeswalker — Inzerva {1}{2/U}{2/R}, loyalty 4 (Mystery
// Booster 2 playtest, S82 gap7 batch f044, #6479):
//
//	"+2: Draw two cards, then discard a card.
//	 −2: Look at the top two cards of each other player's library, then put any number of them on the
//	 bottom of that library and the rest on top in any order. Scry 2.
//	 −4: You get an emblem with "Your opponents play with their hands revealed" and "Whenever an
//	 opponent draws a card, this emblem deals 1 damage to them.""
//
// The −2 is a fateseal 2 on each other player's library in turn (CR 701.29), then a scry 2; the
// prompts queue in that order. The emblem has a hand-reveal static (ADR 0199, read off the owner's
// command-zone emblem) and a draw trigger damaging the drawer.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bbc6c518-40f7-4010-a6fe-c4a73ed80305",
		Name:            "Inzerva, Master of Insights",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		Emblem: &effects.EmblemSpec{
			Label:         "Inzerva, Master of Insights emblem",
			Text:          "Your opponents play with their hands revealed. Whenever an opponent draws a card, this emblem deals 1 damage to them.",
			HandsRevealed: game.HandRevealOpponents,
			Triggered: []game.TriggeredAbility{
				effects.WheneverAnOpponentDraws("Inzerva, Master of Insights emblem — 1 damage to the player who drew",
					func(g *game.Game, item *game.StackItem) error {
						return g.DealDamageToPlayerForEffect(item.SourceCardID, effects.NewContext(g, item).Trigger().Event.Actor, 1)
					}),
			},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+2: Draw two cards, then discard a card.",
				Purpose: game.Purpose{Draws: 2},
				Cost:    effects.LoyaltyCost(2),
				Effect: func(g *game.Game, item *game.StackItem) error {
					if err := (effects.DrawCards{Player: item.Controller, N: 2}).Apply(effects.NewContext(g, item)); err != nil {
						return err
					}
					g.DiscardChoiceForEffect(item.Controller, 1)
					return nil
				},
			},
			{
				Purpose: game.Purpose{Scry: 2},
				Label:   "−2: Look at the top two cards of each other player's library, then put any number of them on the bottom of that library and the rest on top in any order. Scry 2.",
				Cost:    effects.LoyaltyCost(-2),
				Effect: func(g *game.Game, item *game.StackItem) error {
					for _, p := range g.Seats {
						if p == nil || p.Eliminated || p.ID == item.Controller {
							continue
						}
						g.FatesealKeyedForEffect(item.Controller, p.ID, item.SourceCardID, 2, game.KeyedTail{})
					}
					return effects.Scry{Player: item.Controller, N: 2}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:  "−4: You get an emblem with \"Your opponents play with their hands revealed\" and \"Whenever an opponent draws a card, this emblem deals 1 damage to them.\"",
				Cost:   effects.LoyaltyCost(-4),
				Effect: effects.Do(effects.CreateEmblem{}),
			},
		},
	})
}
