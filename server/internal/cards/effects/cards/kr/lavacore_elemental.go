package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lavacore Elemental — Creature — Elemental {2}{R}, 5/3 (Time Spiral, #5595,
// S82 gap batch d083):
//
//	"Vanishing 1 (This creature enters with a time counter on it. At the
//	 beginning of your upkeep, remove a time counter from it. When the last is
//	 removed, sacrifice it.)
//	 Whenever a creature you control deals combat damage to a player, put a time
//	 counter on this creature."
//
// Vanishing is Cmdr2B17Vanishing* (Deep Forest Hermit). The second trigger is
// Bident of Thassa's combat-damage-to-a-player watcher, once per creature that
// dealt it, putting a time counter on this creature if it is still there.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "70b6fde2-f759-4478-926c-b5601b7d903b",
		Name:         "Lavacore Elemental",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Cmdr2B17VanishingEntry(1)},
		Triggered: append(effects.Cmdr2B17VanishingTriggers(),
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CombatDamageToPlayerBy(ev, source.Controller, g)
			}, "Lavacore Elemental — put a time counter on this creature", effects.PutACounterOnThis(game.CounterTime))),
	})
}
