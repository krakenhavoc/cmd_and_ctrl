package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Consuming Aberration — Creature — Horror {3}{U}{B}, */* (EDHREC
// rank 1606):
//
//	"Consuming Aberration's power and toughness are each equal to the
//	 number of cards in your opponents' graveyards.
//	 Whenever you cast a spell, each opponent reveals cards from the
//	 top of their library until they reveal a land card, then puts
//	 those cards into their graveyard."
//
// The size is a characteristic-defining ability (CR 604.3) in layer 7a,
// recomputed whenever a graveyard changes: Tarmogoyf's mechanism, counting
// cards instead of types. The trigger is an ordinary "whenever you cast a
// spell": each opponent's run is revealed to the table as one broadcast
// (S22), then exactly those cards, the land included, go to the graveyard.
// An opponent whose library holds no land puts all of it there, as printed.
//
// The card doesn't say "mill", so this isn't one (ADR 0013, amendment
// 2026-12-28): Bruvac the Grandiloquent doesn't double it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b55fb72-237d-4935-b645-8ebc6eb4140e",
		Name:         "Consuming Aberration",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{MillPlan: true},
		Static: []game.StaticAbility{{
			Label:    "Power and toughness are each equal to the number of cards in your opponents' graveyards.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7A_CDA,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.B14CardsInOpponentsGraveyards(g, source.Controller)
				c.Power = n
				c.Toughness = n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.ByYou, "Consuming Aberration — each opponent mills until a land", func(g *game.Game, item *game.StackItem) error {
				return effects.B14EachOpponentRevealsUntilLand(g, item)
			}),
		},
	})
}
