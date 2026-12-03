package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mine Is the Only Truth — Ongoing Scheme (Duskmourn Commander, GAP7 batch
// f215, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Whenever a player casts a spell, you draw a card.
//	 At the beginning of your upkeep, if you drew a card last turn, abandon
//	 this scheme."
//
// The first trigger watches every cast, the archenemy's own included. The
// upkeep trigger's "if" is an intervening if (CR 603.4): it triggers only
// when the archenemy drew a card during the turn before this one, whoever's
// turn that was (game.Player.DrewLastTurn, written as each turn ends), and
// checks again as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f7d22899-2400-4482-b893-53e652998985",
		Name:         "Mine Is the Only Truth",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true },
				"Mine Is the Only Truth — a player cast a spell; you draw a card",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DrawCards{Player: item.Controller, N: 1}.Apply(effects.NewContext(g, item))
				}),
			{
				Watches: []game.EventKind{game.EventBeginUpkeep},
				Key:     "Mine Is the Only Truth — if you drew a card last turn, abandon this scheme",
				AppliesTo: func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
					return effects.ByYou(ev, source, lki, g) && g.DrewACardLastTurnForEffect(source.Controller)
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					if g.DrewACardLastTurnForEffect(item.Controller) {
						effects.AbandonThisScheme(g, item)
					}
					return nil
				},
			},
		},
	})
}
