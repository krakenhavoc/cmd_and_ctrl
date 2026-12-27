package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Leonin Bola — Artifact — Equipment {1} (Darksteel, S82 OLD gap batch d065,
// #5605):
//
//	"Equipped creature has "{T}, Unattach Leonin Bola: Tap target creature."
//	 Equip {1}"
//
// Razor Boomerang's shape: the equipped creature is granted an activated
// ability whose cost taps it and unattaches the Equipment (UnattachTheGrantor),
// and whose effect is the shared tap-a-creature body.
//
// No simplification.
func init() {
	const grant = "leonin-bola/tap"
	effects.Register(effects.Spec{
		OracleID:     "d5f72164-441e-4e04-8b2b-0d6ab618d22e",
		Name:         "Leonin Bola",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}, Unattach Leonin Bola: Tap target creature.",
				Purpose: effects.TapsCreature(),
				Cost:    effects.Plus(effects.TapCost(), effects.UnattachTheGrantor()),
				Targets: effects.TargetCreature("target creature"),
				Effect:  effects.TapChosenPermanent,
			}},
			Text: "{T}, Unattach Leonin Bola: Tap target creature.",
		}},
		Static:    []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{1}")},
	})
}
