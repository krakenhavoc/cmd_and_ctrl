package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hydradoodle — Creature — Hydra Dog {X}{X}{G}{G}, 0/0 (The List, S82 gap7 batch f021):
//
//	"As this creature enters, roll X six-sided dice. This creature enters
//	 with a number of +1/+1 counters on it equal to the total of those
//	 results.
//	 Reach, trample"
//
// The entry clause is RollXDiceCounters, as Neverwinter Hydra's: X is the
// spell's X, the dice are rolled as the spell resolves and before the
// Hydradoodle enters, and the total rides the entry event as its counters.
// Put onto the battlefield without being cast it rolls nothing (CR 107.3m)
// and enters as a 0/0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "49b567ed-591e-4a57-9573-7a04b1510623",
		Name:                       "Hydradoodle",
		Completeness:               effects.CompletenessFull,
		XMatters:                   true,
		PrintedKeywords:            []string{"reach", "trample"},
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.RollXDiceCounters(game.CounterPlusOne, 6)},
	})
}
