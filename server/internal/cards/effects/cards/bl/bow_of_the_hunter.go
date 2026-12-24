package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const bowOfTheHunterGrant = "bow-of-the-hunter/ping"

// Bow of the Hunter — Hero Artifact — Equipment (Hero's Path, S82 GAP6 batch
// e009, #6479):
//
//	"Equipped creature has "{T}: This creature deals 2 damage to any target."
//	 Equip {2}"
//
// Viridian Longbow's ADR 0093 grant: the quoted ability is the equipped
// creature's own, so the damage is the creature's and the {T} cost keeps
// CR 302.6's summoning-sickness rule.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3bd81f98-a93e-4b35-bdc5-4cc30649130c",
		Name:         "Bow of the Hunter",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: bowOfTheHunterGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: This creature deals 2 damage to any target.",
				Cost:    effects.TapCost(),
				Targets: effects.TargetAny(),
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
				Effect:  effects.DealDamageToTheTarget(2),
			}},
			Text: "{T}: This creature deals 2 damage to any target.",
		}},
		Static:    []game.StaticAbility{effects.GrantAbilitiesToAttached(bowOfTheHunterGrant)},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
