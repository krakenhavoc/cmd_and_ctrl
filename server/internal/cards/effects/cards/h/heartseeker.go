package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Heartseeker — Artifact — Equipment {4} (Darksteel, S82 OLD, #5605):
//
//	"Equipped creature gets +2/+1 and has "{T}, Unattach Heartseeker: Destroy
//	 target creature."
//	 Equip {5}"
//
// Blinding Powder's granted ability, whose cost unattaches the Equipment that grants
// it (UnattachTheGrantor, paid as the ability is activated) beside the creature's
// own {T}; the creature's summoning sickness matters (CR 302.6). The pump is
// PumpAttached.
//
// No simplification.
func init() {
	const grant = "heartseeker/destroy-target-creature"
	const text = "{T}, Unattach Heartseeker: Destroy target creature."
	effects.Register(effects.Spec{
		OracleID:     "9ebd9ceb-05a4-4387-b63e-4c62ead2b98b",
		Name:         "Heartseeker",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
				Cost:    effects.Plus(effects.TapCost(), effects.UnattachTheGrantor()),
				Targets: effects.TargetCreature("target creature"),
				Effect:  effects.DestroyFirstLegalTarget,
			}},
			Text: text,
		}},
		Static:    []game.StaticAbility{effects.PumpAttached(2, 1), effects.GrantAbilitiesToAttached(grant)},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{5}")},
	})
}
