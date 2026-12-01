package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ivy Elemental — Creature — Elemental {X}{G} 0/0 (Ikoria, S82 older-set gap c007, #5512):
//
//	"This creature enters with X +1/+1 counters on it."
//
// Benevolent Hydra's X entry counters: the CR 614.1c clause rides the entry
// pipeline (XCounters), so doublers see them, and X is the value announced as it
// was cast. With X of zero it enters as a 0/0 and dies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "38517711-e570-4337-b269-addcf8bfdd74",
		Name:                       "Ivy Elemental",
		Completeness:               effects.CompletenessFull,
		XMatters:                   true,
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.XCounters(game.CounterPlusOne)},
	})
}
