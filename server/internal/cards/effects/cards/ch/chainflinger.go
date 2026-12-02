package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chainflinger — Creature — Beast {3}{R}, 2/2 (Odyssey, S82 gap batch d011, #5613):
//
//	"{1}{R}, {T}: This creature deals 1 damage to any target.
//	 Threshold — {2}{R}, {T}: This creature deals 2 damage to any target. Activate
//	 only if there are seven or more cards in your graveyard."
//
// Two separate tap abilities; the threshold one is gated at activation (CR 602.5b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cfaf4871-2157-495d-bca8-d169bd1f7ae3",
		Name:         "Chainflinger",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}{R}, {T}: This creature deals 1 damage to any target.",
				Cost:    effects.Plus(effects.ManaCost("{1}{R}"), effects.TapCost()),
				Targets: effects.TargetAny(),
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
				Effect:  effects.B33DamageChosenTargetFromSource(1),
			},
			{
				Label:     "Threshold — {2}{R}, {T}: This creature deals 2 damage to any target. Activate only if there are seven or more cards in your graveyard.",
				Cost:      effects.Plus(effects.ManaCost("{2}{R}"), effects.TapCost()),
				Condition: effects.GraveyardAtLeast(7, nil),
				Targets:   effects.TargetAny(),
				Purpose:   effects.ForTargets(effects.DamageToTarget(0, 2)),
				Effect:    effects.B33DamageChosenTargetFromSource(2),
			},
		},
	})
}
