package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spiritual Sanctuary — Enchantment {2}{W}{W} (Legends, S82 OLD batch 880,
// #5639):
//
//	"At the beginning of each player's upkeep, if that player controls a Plains,
//	 they gain 1 life."
//
// Greener Pastures' shape: "that player" is the one whose upkeep it is, and the
// life is theirs. The "if" is intervening (CR 603.4): that player must control a
// Plains (a land with the Plains subtype, basic or not) as the upkeep begins and
// again as the trigger resolves.
//
// No simplification.
func init() {
	hasPlains := func(g *game.Game, player uuid.UUID) bool {
		for _, id := range g.LandsControlledForEffect(player) {
			if c, ok := g.LookupCardForEffect(id); ok && c.HasSubtypeWord("Plains") {
				return true
			}
		}
		return false
	}
	effects.Register(effects.Spec{
		OracleID:     "91edef61-2487-405c-a3ec-67a814dfeff2",
		Name:         "Spiritual Sanctuary",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{
				Name: "that player controls a Plains",
				Test: func(ctx *effects.Context) bool {
					return ctx.Item != nil && ctx.Item.Trigger != nil && hasPlains(ctx.Game, ctx.Item.Trigger.Event.Actor)
				},
			}, effects.On(game.EventBeginUpkeep, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor != uuid.Nil && hasPlains(g, ev.Actor)
			}, "Spiritual Sanctuary — that player gains 1 life",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					return effects.GainLife{Player: item.Trigger.Event.Actor, Amount: 1}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}
