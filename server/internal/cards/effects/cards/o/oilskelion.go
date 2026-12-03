package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oilskelion — Creature — Construct {5}, 4/4 (Unknown Event, S82 gap7 f065,
// #6479):
//
//	"Oil Sunburst (This enters the battlefield with an oil counter on it for
//	 each color of mana spent to cast it.)
//	 Remove an oil counter from Oilskelion: Oilskelion deals 1 damage to any
//	 target."
//
// Oil sunburst is sunburst with oil counters, so the creature test of CR
// 702.44a does not apply: a CR 614.1c entry clause read off the payment
// (CountersPerColorSpent), as Springmantle Cleric's is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:            "61654a2b-bd08-424b-bc67-7220524470f8",
		Name:                "Oilskelion",
		Completeness:        effects.CompletenessFull,
		ReadsManaSpent:      game.ReadsOwnPayment,
		WantsDistinctColors: true,
		EntersWithCountersFromCast: []game.EntryCountersFromCast{
			effects.CountersPerColorSpent("oil"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove an oil counter from Oilskelion: Oilskelion deals 1 damage to any target.",
			Cost:    effects.RemoveCountersFromThis("oil", 1),
			Targets: effects.TargetAny(),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Effect:  effects.B33DamageChosenTargetFromSource(1),
		}},
	})
}
