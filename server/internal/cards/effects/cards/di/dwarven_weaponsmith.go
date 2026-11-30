package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dwarven Weaponsmith — Creature — Dwarf Artificer {1}{R}, 1/1 (Antiquities, S82 OLD b886, #5640):
//
//	"{T}, Sacrifice an artifact: Put a +1/+1 counter on target creature. Activate only during your
//	 upkeep."
//
// Atog's sacrifice (any artifact you control, picked as the ability is announced) with the upkeep
// window of the Clockwork creatures. A target that is gone takes the ability with it (CR 608.2b), the
// sacrifice already paid.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a3541870-3dc9-4571-be98-c0a2b6c468fb",
		Name:         "Dwarven Weaponsmith",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{T}, Sacrifice an artifact: Put a +1/+1 counter on target creature. Activate only during your upkeep.",
			Cost:      effects.Plus(effects.TapCost(), effects.SacrificeN(1, "an artifact", effects.Artifact())),
			Targets:   effects.TargetCreature("target creature"),
			Condition: effects.DuringYourUpkeep(),
			Effect:    effects.OldB886PutPlusOneCounterOnTarget,
		}},
	})
}
