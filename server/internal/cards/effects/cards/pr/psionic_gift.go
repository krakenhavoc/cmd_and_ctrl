package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Psionic Gift — Enchantment — Aura {1}{U} (Odyssey, S82 gap batch d019, #5613):
//
//	"Enchant creature
//	 Enchanted creature has "{T}: This creature deals 1 damage to any target.""
//
// The granted ability is Prodigal Sorcerer's, carried as a bundle the Aura
// grants to its host (Presence of Gond's shape); "this creature" is the
// enchanted creature, which deals the damage.
func init() {
	const grant = "psionic-gift/ping"
	const text = "{T}: This creature deals 1 damage to any target."
	effects.Register(effects.Spec{
		OracleID:     "842bb10a-f056-4db8-a341-2d20796b99ba",
		Name:         "Psionic Gift",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Cost:    effects.TapCost(),
				Targets: effects.TargetAny(),
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
				Effect:  effects.SourceDealsDamageToEachLegalTarget(1),
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
	})
}
