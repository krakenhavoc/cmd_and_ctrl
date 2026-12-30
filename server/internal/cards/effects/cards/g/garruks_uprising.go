package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Garruk's Uprising — Enchantment {2}{G}:
//
//	"When this enchantment enters, if you control a creature with
//	 power 4 or greater, draw a card.
//	 Creatures you control have trample.
//	 Whenever a creature you control with power 4 or greater enters,
//	 draw a card."
//
// Three clauses, three existing mechanisms: an ETB trigger with an
// intervening-if, a Layer 6 keyword grant, and an ongoing ETB
// watcher. Green's stompy decks play it as a repeatable cantrip that
// also turns off chump blocking.
//
// The two triggers are separate abilities, not one — the ETB clause
// fires exactly once, on the Uprising's own entry, and the ongoing
// clause explicitly excludes the source so an Uprising that is
// somehow a creature could not double-dip on its own arrival.
//
// The ETB clause is an intervening if (CR 603.4): it is checked when
// the trigger would go on the stack and again as it resolves
// (drawIfYouControlPowerFourOrGreater), so a power-4 creature removed
// in response leaves no card. The ongoing clause is not an intervening
// if: its power test is what the entering creature triggers on.
func init() {
	// "When Garruk's Uprising enters, if you control a creature with power
	// 4 or greater, draw a card." It triggers only as the Uprising itself
	// enters (#8494), which Enters declares to the trigger-order check.
	entersDraw := effects.WhenThisEntersIf(func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return effects.YouControlPowerFourOrGreater(g, source.Controller)
	}, "Garruk's Uprising — draw a card", effects.DrawIfYouControlPowerFourOrGreater)
	effects.Register(effects.Spec{
		OracleID:     "3127ae9b-a7a7-43ec-89d7-688f8445b33d",
		Name:         "Garruk's Uprising",
		Completeness: effects.CompletenessFull,
		Purpose: game.Purpose{
			EntersDrawsWith: game.EntersDrawsWithPower4,
			// #6724: the kill search counts it.
			StandingGrant: &game.StandingGrant{Pump: game.Pump{Keywords: []string{"trample"}}},
		},
		Static: []game.StaticAbility{{
			Layer:          game.Layer6Ability,
			Label:          "Creatures you control have trample.",
			GrantsKeywords: []string{"trample"}, // #7498, ADR 0242
			// #9903: it applies by type and controller and gives trample,
			// reading no keyword, so a batch that grants keywords beside it
			// (Rumbleweed's trample) isn't left asking.
			KeywordBlind: true,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				for _, k := range c.Abilities {
					if k == "trample" {
						return
					}
				}
				c.Abilities = append(c.Abilities, "trample")
			},
		}},
		Triggered: []game.TriggeredAbility{
			entersDraw,
			// #8494: the filter as data, so a token too weak to trigger it
			// doesn't make a batch ask for an order.
			// #10232: and its draw declared (ADR 0241's draws_at_power, as
			// Elemental Bond's), so the bot counts the cards a 4-power
			// creature's entry draws against its library.
			effects.TriggerWithPurpose(effects.WithEntryMinPower(effects.WithEntryCreature(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.CardID == source.InstanceID {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() &&
					c.Controller == source.Controller &&
					c.CurrentPower() >= 4
			}, "Garruk's Uprising — draw a card", effects.Do(effects.DrawCards{N: 1})), true), 4),
				game.Purpose{Fires: game.FiresCreatureEnters, Draws: 1, DrawsAtPower: 4}),
		},
	})
}
