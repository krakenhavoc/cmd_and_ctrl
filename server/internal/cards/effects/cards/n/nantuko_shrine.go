package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nantuko Shrine — Enchantment {1}{G}{G} (Odyssey, S82 gap batch d017, #5613):
//
//	"Whenever a player casts a spell, that player creates X 1/1 green Squirrel
//	 creature tokens, where X is the number of cards in all graveyards with the
//	 same name as that spell."
//
// The caster and the spell's name ride the trigger from the cast event. X is
// counted as the trigger resolves (CR 608.2h), and the spell, still on the
// stack, is not in a graveyard; a spell no longer there uses the name it was
// cast with. The caster creates the tokens.
func init() {
	const label = "Nantuko Shrine — that player creates X 1/1 green Squirrel creature tokens"
	effects.Register(effects.Spec{
		OracleID:     "fc32ec2b-5432-41cc-ab4c-d9f986126392",
		Name:         "Nantuko Shrine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventCast},
			AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventCast && ev.CardID != uuid.Nil && ev.Actor != uuid.Nil
			},
			Key: label,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, label)
				item.Params.Player = ev.Actor
				if c, ok := g.LookupCardForEffect(ev.CardID); ok {
					item.Params.Name = c.Name
				}
				return item
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if item.Params.Name == "" {
					return nil
				}
				n := effects.OldD017NamedInAllGraveyards(ctx, item.Params.Name)
				if n <= 0 {
					return nil
				}
				return effects.CreateToken{Controller: item.Params.Player, Template: effects.TokenCard("1/1 green Squirrel"), N: n}.Apply(ctx)
			},
		}},
	})
}
