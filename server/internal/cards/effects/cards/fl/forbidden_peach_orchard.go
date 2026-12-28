package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Forbidden Peach Orchard — Plane — Atlanta (Unknown Event playtest, GAP7 seam
// S7-02; S82 GAP7 batch f195, #6479):
//
//	"When you planeswalk here, each player draws a card. Then each player may put
//	 a land card from their hand onto the battlefield.
//	 Whenever you tap a nonbasic land for mana, each opponent creates a Food
//	 token. (It's an artifact with "{2}, {T}, Sacrifice this token: You gain 3
//	 life.")
//	 Whenever chaos ensues, create an 0/0 green Worm creature token with
//	 trample. Put X +1/+1 counters on it, where X is the number of Foods on the
//	 battlefield."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The planeswalk
// ability draws for each player in turn order from the controller, then asks
// each in the same order about a land (a put, each player's own, CR 110.2a).
// "Whenever you tap a nonbasic land for mana" is an ordinary triggered ability
// (not a mana ability: it adds nothing) off the activation of a mana ability of
// a land that is now tapped, Manabarbs' reading, and the land has no Basic
// supertype as it stands. X is counted as the chaos ability resolves, after
// the Worm exists (a Food is a Food whoever controls it), and the counters are
// put on the token, not given as it enters.
//
// No simplification.
func init() {
	walk := effects.WhenYouPlaneswalkToThis("Forbidden Peach Orchard — each player draws a card, then each player may put a land card from their hand onto the battlefield",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			for _, p := range effects.PlayersInTurnOrderFrom(g, item.Controller) {
				if err := (effects.DrawCards{Player: p, N: 1}).Apply(ctx); err != nil {
					return err
				}
			}
			return orchardEachPlayerMayPutALandFromHand(ctx)
		})
	tap := effects.On(game.EventManaAbilityActivated,
		func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			if ev.Actor != source.Controller || !effects.B20LandTappedForMana(ev, g) {
				return false
			}
			land, ok := g.LookupCardForEffect(ev.Source)
			return ok && !effects.IsBasicLand(land)
		},
		"Forbidden Peach Orchard — each opponent creates a Food token",
		func(g *game.Game, item *game.StackItem) error {
			return effects.EachOpponentCreatesAFood(effects.NewContext(g, item))
		})
	// tap70 (#8651): declared for the auto-tapper, which tiers a nonbasic
	// land the planar controller taps as one that feeds the table. The
	// trigger still fires by its own AppliesTo.
	tap.TapToll = game.TapToll{Gift: true, ControllerOnly: true, Nonbasic: true}
	chaos := effects.WheneverChaosEnsues("Forbidden Peach Orchard — create an 0/0 green Worm creature token with trample and put X +1/+1 counters on it, where X is the number of Foods on the battlefield",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			return effects.CreateToken{Controller: item.Controller, Template: effects.F195WormToken(), N: 1, Then: ctx.ItemTail(orchardWormCounters)}.Apply(ctx)
		})
	effects.Register(effects.Spec{
		OracleID:     "2c8f3a32-6dc7-42e4-9a14-2ff376e157d0",
		Name:         "Forbidden Peach Orchard",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{walk, tap, chaos},
	})
}

// orchardWormCounters is "put X +1/+1 counters on it, where X is the number of
// Foods on the battlefield". An on-disk key, never renamed, never reused.
var orchardWormCounters = effects.CountersOnTheTokens("f195/orchard-worm-counters", func(ctx *effects.Context) int {
	return effects.FoodsOnTheBattlefield(ctx.Game, ctx.Controller())
})

// orchardNext asks the next player in turn order about the land clause once
// one has answered. A keyed tail; an on-disk key, never renamed, never reused.
var orchardNext game.TailRef

// orchardEachPlayerMayPutALandFromHand is "each player may put a land card from
// their hand onto the battlefield" (Forbidden Peach Orchard): the planar
// controller first, then each other player in turn order, each answering their
// own question (a put, not a play; that player puts it, CR 110.2a) before the
// next is asked.
func orchardEachPlayerMayPutALandFromHand(ctx *effects.Context) error {
	return orchardAsk(ctx, ctx.Controller())
}

func orchardAsk(ctx *effects.Context, player uuid.UUID) error {
	put := effects.MayPutALandFromHand("Forbidden Peach Orchard")
	put.Player = player
	put.ThenTail = orchardNext
	put.ThenItem = true
	return ctx.Game.PutByEnteringPlayerForEffect(func() error { return put.Apply(ctx) })
}

func init() {
	orchardNext = effects.PutFromHandTail("f195/orchard-land-then-next-player", func(ctx *effects.Context, r effects.PutFromHandResult) error {
		order := effects.PlayersInTurnOrderFrom(ctx.Game, ctx.Item.Controller)
		for i, p := range order {
			if p == r.Player && i+1 < len(order) {
				return orchardAsk(ctx, order[i+1])
			}
		}
		return nil
	})
}
