package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spinal Villain — Creature — Beast {2}{R}, 1/2 (Legends, S82 OLD batch 876, #5639):
//
//	"{T}: Destroy target blue creature."
//
// A tap-activated destroy over a blue creature (judged through the layers on announcement and
// resolution); regeneration and indestructible apply, and summoning sickness bars the {T}.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "990c0359-c2d6-4a3c-aa0b-1904da805e15",
		Name:         "Spinal Villain",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Destroy target blue creature.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target blue creature", effects.OfColor("U")),
			Effect:  effects.DestroyChosenPermanent,
		}},
	})
}
