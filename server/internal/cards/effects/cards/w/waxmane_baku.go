package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Waxmane Baku — Creature — Spirit {2}{W}, 2/2 (Betrayers of Kamigawa,
// #5602):
//
//	"Whenever you cast a Spirit or Arcane spell, you may put a ki counter
//	 on this creature.
//	 {1}, Remove X ki counters from this creature: Tap X target creatures."
//
// X is the number of ki counters the cost removes, announced with the
// activation (CR 602.2b), so the target count is fixed by it before the
// targets are chosen (CR 601.2c): TargetsCountedByTheCountersRemoved
// (variable_target_counts.go). Each target still legal as the ability
// resolves is tapped. X may be 0, which taps nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bb23221a-f1d0-421d-9769-132e2b26b804",
		Name:         "Waxmane Baku",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WheneverYouCast(effects.Or(effects.Subtype("Spirit"), effects.Subtype("Arcane")),
				"Waxmane Baku — put a ki counter on this creature", effects.PutACounterOnThis("ki")),
				"Waxmane Baku — put a ki counter on it?"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Remove X ki counters from this creature: Tap X target creatures.",
			Purpose: game.Purpose{Answers: game.AnswerRestrict, TapsCreature: true},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.RemoveCountersXFromThis("ki", 0)),
			Targets: effects.TargetsCountedByTheCountersRemoved(effects.TargetCreature("X target creatures")),
			Effect:  effects.S82OldB726TapEachLegalTarget,
		}},
	})
}
