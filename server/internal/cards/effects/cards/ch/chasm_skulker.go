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
			effects.On(game.EventDrawCard, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Actor == source.Controller
			}, "Chasm Skulker — put a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
			// #8820: a Squid per +1/+1 counter, declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Chasm Skulker — create a 1/1 Squid with islandwalk for each +1/+1 counter it had",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					info, ok := ctx.SourcePermanent()
					if !ok || info.Counters[game.CounterPlusOne] <= 0 {
						return nil
					}
					return effects.CreateToken{
						Controller: item.Controller,
						Template:   effects.TokenCard("1/1 blue Squid with islandwalk"),
						N:          info.Counters[game.CounterPlusOne],
					}.Apply(ctx)
				}),
				game.Purpose{Fires: game.FiresSelfDies, TokensCounted: game.TokenCountSourcePlusOneCounters, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "islandwalk"}),
		},
	})
}
