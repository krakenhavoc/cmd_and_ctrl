package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dreadmobile — Artifact — Vehicle {2}{B}, 3/3 (Modern Horizons 3, #5948):
//
//	"Menace
//	 {1}, Sacrifice another artifact or creature: Put a +1/+1 counter on this
//	 Vehicle.
//	 Crew 1"
//
// Menace is the printed keyword and crew is the shared Crew ability (the
// Vehicle is a creature only after it resolves, CR 301.7). The sacrifice is a
// cost naming another artifact or creature you control (CR 602.2b), so it is
// paid before the counter resolves: the counter is put on the Vehicle itself
// whether or not it is a creature then, and a Vehicle that has left does
// nothing (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "51cc270d-55c8-4b6b-a6d7-f98d7b8e5185",
		Name:            "Dreadmobile",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}, Sacrifice another artifact or creature: Put a +1/+1 counter on this Vehicle.",
				Purpose: game.Purpose{Answers: game.AnswerSacOutlet | game.AnswerPump, SourceCounters: 1},
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeAnotherN(1, "another artifact or creature", effects.Or(effects.Artifact(), effects.Creature()))),
				Effect:  effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}),
			},
			{
				Label:   "Crew 1",
				Cost:    effects.CrewCost(1),
				Purpose: game.Purpose{Answers: game.AnswerAnimate},
				Effect:  effects.CrewEffect("Dreadmobile"),
			},
		},
	})
}
