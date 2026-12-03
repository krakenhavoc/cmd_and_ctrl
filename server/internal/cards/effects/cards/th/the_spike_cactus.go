package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Spike Cactus — Legendary Creature — Spike {1}{G}{G}, 0/0 (Unknown Event,
// S82 gap7 f077, #6479):
//
//	"The Spike Cactus enters the battlefield with +1/+1 counters on it equal to
//	 the amount of mana spent to cast it.
//	 {2}, Remove a +1/+1 counter from The Spike Cactus: Put a +1/+1 counter on
//	 target creature."
//
// Kurbis, Harvest Celebrant's entry clause (CR 614.1c, read off the spell's
// payment record, so a cast for less or for free enters with fewer counters, as
// printed) and its remove-a-counter cost. The counter goes on any creature,
// itself included; a target gone by resolution gets nothing, though the cost
// is already paid.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "ab9cba15-4393-4cc5-8324-dae98a9e7642",
		Name:           "The Spike Cactus",
		ReadsManaSpent: game.ReadsOwnPayment,
		Completeness:   effects.CompletenessFull,
		EntersWithCountersFromCast: []game.EntryCountersFromCast{{
			Kind:  game.CounterPlusOne,
			Count: func(cast game.CastCounts) int { return cast.ManaSpent },
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Remove a +1/+1 counter from The Spike Cactus: Put a +1/+1 counter on target creature.",
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.RemoveCountersFromThis(game.CounterPlusOne, 1)),
			Targets: effects.TargetCreature("target creature"),
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Effect:  effects.B36CounterOnChosenAnimal,
		}},
	})
}
