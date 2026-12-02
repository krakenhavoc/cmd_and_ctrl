package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deep Dish Pizza — Artifact — Food, no mana cost (Unknown Event, S82 gap7
// f055, #6479):
//
//	"Suspend 2—{2} (Deep Dish Pizza has no mana cost and must be suspended.)
//	 {2}, Sacrifice Deep Dish Pizza: Gain 3 life, draw three cards, and Deep
//	 Dish Pizza deals 3 damage to each opponent."
//
// Ancestral Vision's shape: with no mana cost it can never be cast from hand
// (CR 118.6), so suspend is how it reaches the battlefield; the last time
// counter's free cast resolves it as a permanent. The pizza deals its damage
// as it last existed (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0b68594c-0146-4f0d-b569-8bcf443514aa",
		Name:         "Deep Dish Pizza",
		Completeness: effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{
			effects.Suspend(2, "{2}"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Sacrifice Deep Dish Pizza: Gain 3 life, draw three cards, and Deep Dish Pizza deals 3 damage to each opponent.",
			Purpose: game.Purpose{Draws: 3, Answers: game.AnswerValue},
			Cost:    game.AbilityCost{Mana: "{2}", SacrificeSelf: true},
			Effect:  effects.Do(effects.GainLife{Amount: 3}, effects.DrawCards{N: 3}, effects.DamageEachOpponent{N: 3}),
		}},
	})
}
