package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// One Does Not — Enchantment — Aura {1}{U} (Unknown Event, S82 gap7 f065,
// #6479):
//
//	"Enchant creature
//	 Enchanted creature does not simply untap during its controller's untap
//	 step.
//	 Enchanted creature has nonbasic landwalk."
//
// Claustrophobia's untap restriction (EnchantedDoesntUntap) and Trailblazer's
// Boots' layer-6 grant of nonbasic landwalk (GrantToAttached), on one Aura.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "430fd12c-cbcc-42af-a36a-5df0232f5112",
		Name:                  "One Does Not",
		Completeness:          effects.CompletenessFull,
		Targets:               effects.EnchantCreature(),
		Purpose:               game.Purpose{Aura: game.AuraHarm},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.EnchantedDoesntUntap()},
		Static:                []game.StaticAbility{effects.GrantToAttached("nonbasic landwalk")},
	})
}
