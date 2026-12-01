package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mirrodin's Core — Land (Jumpstart, S82 older-set gap c006, #5510):
//
//	"{T}: Add {C}.
//	 {T}: Put a charge counter on this land.
//	 {T}, Remove a charge counter from this land: Add one mana of any color."
//
// Throne of Makindi's three rows: two mana abilities and an ordinary activated
// ability. Putting a counter on adds no mana, so it is not a mana ability and
// uses the stack; the counter comes off as part of the third's cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ea53adbe-3f9a-4847-87c7-723ac2789918",
		Name:         "Mirrodin's Core",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{C}",
				Label:    "Add {C}",
			},
			{
				Cost: effects.ManaAbilityCost{
					Tap:            true,
					RemoveCounters: effects.RemoveCountersFromThis(game.CounterCharge, 1).RemoveCounters,
				},
				Produced: "{W|U|B|R|G}",
				Label:    "Remove a charge counter: Add one mana of any color",
			},
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Put a charge counter on this land.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect:  effects.Do(effects.CounterOnThis{Kind: game.CounterCharge, N: 1}),
		}},
	})
}
