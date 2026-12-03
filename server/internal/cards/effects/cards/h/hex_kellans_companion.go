package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hex, Kellan's Companion — Legendary Creature — Dog {1}{G}, 1/1 (Alchemy:
// Wilds of Eldraine, S82 GAP7 f132, #6479):
//
//	"Haste
//	 Whenever you cast an Adventure spell, if Hex, Kellan's Companion is on
//	 the battlefield or in exile, it perpetually gets +1/+1. Then if it's on
//	 the battlefield, exile it with a fetch counter on it.
//	 Whenever you cast a spell from exile, if Hex is in exile with a fetch
//	 counter on it, put it onto the battlefield."
//
// Two triggers, both watching from exile (CR 113.6, the owner is "you",
// CR 108.4). The first is the card's own perpetual +1/+1 (S7-04), made
// wherever it is, with the intervening "if" rechecked as it resolves
// (CR 603.4); then a Hex on the battlefield is exiled and, once it has
// reached exile, gets a fetch counter. The second needs the fetch counter
// (an ordinary counter on a card in exile, which a card leaving exile loses,
// CR 400.7), and puts it onto the battlefield under its owner's control.
//
// No simplification.
func init() {
	const (
		fetch      = "fetch"
		firstLabel = "Hex, Kellan's Companion — it perpetually gets +1/+1; then if it's on the battlefield, exile it with a fetch counter on it"
	)
	inZone := func(g *game.Game, id uuid.UUID, kinds ...game.ZoneKind) bool {
		z := g.FindCardZoneForEffect(id)
		if z == nil {
			return false
		}
		for _, k := range kinds {
			if z.Kind == k {
				return true
			}
		}
		return false
	}
	first := effects.On(game.EventCast, effects.YouCast(effects.AdventureSpellCast()), firstLabel, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		id := ctx.Source()
		if !inZone(g, id, game.ZoneBattlefield, game.ZoneExile) {
			return nil
		}
		if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
			return err
		}
		if !inZone(g, id, game.ZoneBattlefield) {
			return nil
		}
		return effects.ExileTarget{Target: id, ThenTail: ctx.ItemTail(hexFetchCounter)}.Apply(ctx)
	})
	first.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneExile}
	second := effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.Kind != game.EventCast || ev.Actor != source.Controller || ev.OldZone != game.ZoneExile {
			return false
		}
		return inZone(g, source.InstanceID, game.ZoneExile) && source.Counters[fetch] > 0
	}, "Hex, Kellan's Companion — put it onto the battlefield", func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		id := ctx.Source()
		c, ok := g.LookupCardForEffect(id)
		if !ok || !inZone(g, id, game.ZoneExile) || c.Counters[fetch] <= 0 {
			return nil
		}
		return effects.ReturnFromExile{Target: id, Controller: c.Owner}.Apply(ctx)
	})
	second.Zones = []game.ZoneKind{game.ZoneExile}
	effects.Register(effects.Spec{
		OracleID:        "744bee19-7c44-4968-b82a-3f4101f08d58",
		Name:            "Hex, Kellan's Companion",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered:       []game.TriggeredAbility{first, second},
	})
}

// hexFetchCounter puts the fetch counter on Hex once it is in exile. An
// on-disk key: never renamed, never reused.
var hexFetchCounter = effects.CardTail("exile/gap7-f132-hex-fetch-counter", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := ctx.Game.AddCounterForEffect(id, "fetch", 1); err != nil {
			return err
		}
	}
	return nil
})
