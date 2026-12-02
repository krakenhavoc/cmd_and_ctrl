package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Healer's Headdress — Artifact — Equipment {2} (Fifth Dawn, #5604):
//
//	"Equipped creature gets +0/+2 and has '{T}: Prevent the next 1 damage
//	 that would be dealt to any target this turn.'
//	 {W}{W}: Attach this Equipment to target creature you control.
//	 Equip {1}"
//
// Hot Springs' granted prevention over the equipped creature, Sparring
// Collar's instant-speed attach.
//
// No simplification.
func init() {
	const grant = "healers-headdress/prevent"
	effects.Register(effects.Spec{
		OracleID:     "bf689834-dcb7-4370-a986-bf542f88aba5",
		Name:         "Healer's Headdress",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: Prevent the next 1 damage that would be dealt to any target this turn.",
				Purpose: game.Purpose{Answers: game.AnswerPrevent},
				Cost:    effects.TapCost(),
				Targets: effects.TargetAny(),
				Effect:  effects.PreventNextOneDamageToTheTarget("Healer's Headdress"),
			}},
			Text: "{T}: Prevent the next 1 damage that would be dealt to any target this turn.",
		}},
		Static: []game.StaticAbility{
			effects.PumpAttached(0, 2),
			effects.GrantAbilitiesToAttached(grant),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{W}{W}: Attach this Equipment to target creature you control.",
				Cost:    effects.ManaCost("{W}{W}"),
				Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
				Effect:  effects.AttachSourceToTarget,
			},
			effects.EquipAbility("{1}"),
		},
	})
}
