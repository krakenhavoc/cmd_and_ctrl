package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Coal Golem — Artifact Creature — Golem {5}, 3/3 (The Dark, S82 OLD b863,
// #5638):
//
//	"{3}, Sacrifice this creature: Add {R}{R}{R}."
//
// A mana ability (CR 605.1a) whose cost is mana and the sacrifice of its own
// source (Astrolabe's shape, with no {T}), so it works the turn the Golem
// arrives. The Golem is gone as the mana is added.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "64b63847-27dd-469b-aad3-58e061f92817",
		Name:         "Coal Golem",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Mana: "{3}", Sacrifice: true},
			Produced: "{R}{R}{R}",
			Label:    "{3}, Sacrifice this creature: Add {R}{R}{R}.",
		}},
	})
}
