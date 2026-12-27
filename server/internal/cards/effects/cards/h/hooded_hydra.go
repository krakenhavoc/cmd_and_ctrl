package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hooded Hydra — Creature — Snake Hydra {X}{G}{G}, 0/0 (Murders at
// Karlov Manor Commander):
//
//	"This creature enters with X +1/+1 counters on it.
//	 When this creature dies, create a 1/1 green Snake creature token for
//	 each +1/+1 counter on it.
//	 Morph {3}{G}{G}
//	 As this creature is turned face up, put five +1/+1 counters on it."
//
// Cast face up it enters with X counters (Feral Hydra's XCounters). Cast
// face down for {3} there is no X and it has no abilities (CR 708.2a), so
// it enters a bare 2/2; turning it up puts five counters on it as a
// CR 614.1e replacement, before anything sees it (CR 708.11). The
// Snakes are counted from the Hydra's last-known information when it
// dies (CR 603.10, CR 608.2h): Ribtruss Roaster's count, counters of
// every source included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "637ddd65-112d-40f7-9bab-a61724d9165c",
		Name:                       "Hooded Hydra",
		Completeness:               effects.CompletenessFull,
		XMatters:                   true,
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.XCounters(game.CounterPlusOne)},
		AlternativeCosts: []game.AlternativeCost{
			effects.AsTurnedFaceUp(effects.Morph("{3}{G}{G}"), game.AsTurnedFaceUpCounters{N: 5}),
		},
		Triggered: []game.TriggeredAbility{
			// #8820: a Snake per +1/+1 counter, declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Hooded Hydra — create a 1/1 green Snake for each +1/+1 counter on it",
				effects.Do(effects.CreateTokensForEach{
					Template: effects.TokenCard("1/1 green Snake"),
					Name:     "the +1/+1 counters on it",
					Count:    effects.SocB9PlusOneCountersOnSource,
				})),
				game.Purpose{Fires: game.FiresSelfDies, TokensCounted: game.TokenCountSourcePlusOneCounters, CreatureTokenPower: 1, CreatureTokenToughness: 1}),
		},
	})
}
