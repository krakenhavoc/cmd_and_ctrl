package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deadly Grub — Creature — Insect {2}{B}, 3/1 (Planar Chaos, #5595, S82 gap
// batch d081):
//
//	"Vanishing 3 (This creature enters with three time counters on it. At the
//	 beginning of your upkeep, remove a time counter from it. When the last is
//	 removed, sacrifice it.)
//	 When this creature dies, if it had no time counters on it, create a 6/1
//	 green Insect creature token with shroud."
//
// Vanishing is Cmdr2B17Vanishing* (Deep Forest Hermit). The dies trigger is
// Chronozoa's: an intervening "if" (CR 603.4) on the time counters it had as it
// last existed (LastKnownCountersForEffect, CR 603.10a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "093112dd-ebfd-4983-9357-0a9b07e10bb1",
		Name:         "Deadly Grub",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Replacements: []game.ReplacementEffect{effects.Cmdr2B17VanishingEntry(3)},
		Triggered: append(effects.Cmdr2B17VanishingTriggers(), game.TriggeredAbility{
			Watches: []game.EventKind{game.EventLTB},
			Key:     "Deadly Grub — create a 6/1 green Insect creature token with shroud",
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CardDied(ev, source) && g.LastKnownCountersForEffect(ev.CardID)[game.CounterTime] == 0
			},
			Effect: effects.Do(effects.CreateToken{Template: effects.TokenCard("6/1 green Insect with shroud"), N: 1}),
		}),
	})
}
