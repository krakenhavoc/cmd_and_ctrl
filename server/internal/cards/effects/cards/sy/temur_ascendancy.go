package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Temur Ascendancy — Enchantment {G}{U}{R} (EDHREC rank 886):
//
//	"Creatures you control have haste.
//	 Whenever a creature you control with power 4 or greater enters,
//	 you may draw a card."
//
// The big-creature deck's haste anthem and card engine. Haste is a
// Layer 6 grant (Garruk's Uprising's trample, with the keyword the
// summoning-sickness gate honours); the draw is Garruk's Uprising's
// second trigger with a "you may" — CurrentPower, so an anthem or
// counters that lift a 3-power creature to 4 as it lands count, as
// printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e68dc47c-692f-4420-9799-eee104017273",
		Name:         "Temur Ascendancy",
		Completeness: effects.CompletenessFull,
		// #8294: the kill search reads the haste it gives the team.
		Purpose: game.Purpose{StandingGrant: &game.StandingGrant{Pump: game.Pump{Keywords: []string{"haste"}}}},
		Static: []game.StaticAbility{{
			Label:          "Creatures you control have haste.",
			GrantsKeywords: []string{"haste"}, // #7498, ADR 0242
			Layer:          game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				if !effects.EotHasAbility(c.Abilities, "haste") {
					c.Abilities = append(c.Abilities, "haste")
				}
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.OptionalDraw(effects.WithEntryCreature(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.IsCreature() && c.CurrentPower() >= 4
			}, "Temur Ascendancy — draw a card", effects.Do(effects.DrawCards{N: 1})), true), "Temur Ascendancy — draw a card?", 1),
		},
	})
}
