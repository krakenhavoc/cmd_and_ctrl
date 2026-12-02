package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chronozoa — Creature — Illusion {3}{U}, 3/3 (Time Spiral, #5595, S82 gap
// batch d081):
//
//	"Flying
//	 Vanishing 3 (This creature enters with three time counters on it. At the
//	 beginning of your upkeep, remove a time counter from it. When the last is
//	 removed, sacrifice it.)
//	 When this creature dies, if it had no time counters on it, create two
//	 tokens that are copies of it."
//
// Vanishing is Cmdr2B17Vanishing* (Deep Forest Hermit). The dies trigger reads
// the time counters the creature had as it last existed on the battlefield
// (LastKnownCountersForEffect, CR 603.10a), an intervening "if" (CR 603.4): a
// Chronozoa that is sacrificed to vanishing had none, one that is killed with
// counters left makes nothing. Its two copies are tokens made from its
// last-known characteristics (Vaultborn Tyrant's copy), each entering with its
// own three time counters.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "29ccf76e-dfa3-4144-8ec2-6d56ae0bfa9e",
		Name:            "Chronozoa",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Purpose:         game.Purpose{Tokens: 2},
		Replacements:    []game.ReplacementEffect{effects.Cmdr2B17VanishingEntry(3)},
		Triggered: append(effects.Cmdr2B17VanishingTriggers(), game.TriggeredAbility{
			Watches: []game.EventKind{game.EventLTB},
			Key:     "Chronozoa — create two tokens that are copies of it",
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CardDied(ev, source) && g.LastKnownCountersForEffect(ev.CardID)[game.CounterTime] == 0
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CreateTokenCopy{Controller: item.Controller, Copy: item.SourceCardID, N: 2}.Apply(effects.NewContext(g, item))
			},
		}),
	})
}
