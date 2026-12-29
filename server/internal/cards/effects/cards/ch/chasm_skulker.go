package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chasm Skulker — Creature — Squid Horror {2}{U} (1/1):
//
//	"Whenever you draw a card, put a +1/+1 counter on this creature.
//	 When this creature dies, create X 1/1 blue Squid creature tokens
//	 with islandwalk, where X is the number of +1/+1 counters on this
//	 creature. (They can't be blocked as long as defending player
//	 controls an Island.)"
//
// The draw trigger fires once per card drawn. X is read from the
// counters the Skulker had as it died (last-known information,
// CR 608.2h, via SourcePermanent), because the card is already in the
// graveyard, with no counters, by the time the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "69facbc7-3859-4716-b627-5199571fb3cf",
		Name:         "Chasm Skulker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouDrawOnly(effects.On(game.EventDrawCard, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Actor == source.Controller
			}, "Chasm Skulker — put a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}))),
			chasmSkulkerDies(),
		},
	})
}

// chasmSkulkerDies is the death row (#8743): the count is the +1/+1
// counters it had as it last existed (CR 603.10a), frozen on the item, so
// the step is a declared one. An item saved before then reads them as it
// resolves, as the row did.
func chasmSkulkerDies() game.TriggeredAbility {
	const label = "Chasm Skulker — create a 1/1 Squid with islandwalk for each +1/+1 counter it had"
	// #8820: a Squid per +1/+1 counter, declared.
	row := effects.TriggerWithPurpose(effects.WhenThisDies(label, effects.Do(effects.CreateTokensForItemAmount{Template: effects.TokenCard("1/1 blue Squid with islandwalk"), OrSourcePlusOneCounters: true})),
		game.Purpose{Fires: game.FiresSelfDies, TokensCounted: game.TokenCountSourcePlusOneCounters, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "islandwalk"})
	row.Build = func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Amount = effects.LastKnownPlusOneCounters(g, source.InstanceID)
		return item
	}
	return row
}
