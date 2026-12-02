package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ravaging Riftwurm — Creature — Wurm {1}{G}{G}, 6/6 (Future Sight, #5594):
//
//	"Kicker {4}
//	 Vanishing 2
//	 If this creature was kicked, it enters with three additional time counters
//	 on it."
//
// Waning Wurm's vanishing (two entry counters, the upkeep removal and the
// last-counter sacrifice, CR 702.63a) with Kavu Aggressor's kicked entry
// counters: three more time counters per kick paid (CR 614.1c), so a kicked
// Riftwurm enters with five.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "a71448ce-8d57-418e-b862-bd526726074d",
		Name:                       "Ravaging Riftwurm",
		Completeness:               effects.CompletenessFull,
		OptionalCosts:              []game.AdditionalCost{effects.Kicker("{4}")},
		Replacements:               []game.ReplacementEffect{effects.Cmdr2B17VanishingEntry(2)},
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.CountersPerKick(game.CounterTime, 3)},
		Triggered:                  effects.Cmdr2B17VanishingTriggers(),
	})
}
