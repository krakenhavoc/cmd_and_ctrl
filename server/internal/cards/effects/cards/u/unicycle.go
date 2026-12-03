package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unicycle — Artifact — Equipment Vehicle {2}, 3/1 (Mystery Booster 2 playtest, S82 gap7 batch f043,
// #6479):
//
//	"First strike, haste
//	 Equipped creature has first strike and haste.
//	 Equip {1}
//	 Crew 1"
//
// Rover Blades' shape: the keywords are its own while it is a creature, the equipped creature gets
// them through the attachment grants, and the engine keeps the rule for an Equipment that is also a
// creature (CR 301.5c): a crewed Unicycle can't equip, and one that is attached when it becomes a
// creature falls off.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "40cabb8b-d9bd-40ba-9624-c4526bf0f888",
		Name:            "Unicycle",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "haste"},
		Static: []game.StaticAbility{
			effects.GrantToAttached("first strike"),
			effects.GrantToAttached("haste"),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{1}"),
			{
				Label:   "Crew 1",
				Cost:    effects.CrewCost(1),
				Purpose: game.Purpose{Answers: game.AnswerAnimate},
				Effect:  effects.CrewEffect("Unicycle"),
			},
		},
	})
}
