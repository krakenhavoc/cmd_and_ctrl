package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b874_helpers.go — shared pieces for Legends, S82 OLD batch 874
// (#5639).

// OldB874ManaBattery is the spec of a Mana Battery of one color, Black Mana
// Battery's shape: banking a charge counter is an activated ability (it adds
// no mana, so it uses the stack, CR 605.1a), and the payout is a mana ability
// whose cost removes ANY NUMBER of charge counters, zero included. It always
// adds one mana of its color and one more for each counter that really came
// off, read back through the paid-cost record because by the time the mana is
// minted the counters are gone.
func OldB874ManaBattery(oracleID, name, color string) Spec {
	return Spec{
		OracleID:     oracleID,
		Name:         name,
		Completeness: CompletenessFull,
		ManaAbilities: []ManaAbility{{
			Cost: ManaAbilityCost{
				Tap:            true,
				RemoveCounters: RemoveCountersXFromThis(game.CounterCharge, 0).RemoveCounters,
			},
			ProducedForPaid: func(_ *game.Game, _, _ uuid.UUID, paid game.PaidCost) game.ManaOutput {
				return game.ManaOutput{Amount: game.ManaAmount{Options: []string{color}, N: 1 + paid.CountersRemoved}}
			},
			Label: "Remove any number of charge counters: Add {" + color + "}, then {" + color + "} for each",
		}},
		Activated: []ActivatedAbility{{
			Label:   "{2}, {T}: Put a charge counter on this artifact.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    Plus(ManaCost("{2}"), TapCost()),
			Effect:  PutChargeCounterOnThis,
		}},
	}
}
