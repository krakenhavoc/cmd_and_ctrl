package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pouncing Wurm — Creature — Wurm {3}{G}, 3/3 (Planar Chaos, #5595, S82 gap
// batch d084):
//
//	"Kicker {2}{G} (You may pay an additional {2}{G} as you cast this spell.)
//	 If this creature was kicked, it enters with three +1/+1 counters on it and
//	 with haste."
//
// Pouncing Kavu's pair: the counters ride the cast (CountersPerKick, three per
// kick) and the haste is a keyword grant to the permanent that came from a
// kicked spell (CR 702.33d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "3e299484-32e9-4646-9032-062d08a70bb9",
		Name:                       "Pouncing Wurm",
		Completeness:               effects.CompletenessFull,
		OptionalCosts:              []game.AdditionalCost{effects.Kicker("{2}{G}")},
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.CountersPerKick(game.CounterPlusOne, 3)},
		Static:                     []game.StaticAbility{effects.B16GrantKeywords(effects.GapB53ThisWasKicked, "haste")},
	})
}
