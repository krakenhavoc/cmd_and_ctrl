package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cloak of the Philosopher — Hero Artifact — Equipment (Hero's Path, S82 GAP6
// batch e009, #6479):
//
//	"Equipped creature gets +1/+1.
//	 {2}: Untap equipped creature.
//	 Equip {2}"
//
// A +1/+1 static read off the attachment, the equip row, and Pemmin's Aura's
// "untap the host" ability: the host is found as the ability resolves, and a
// Cloak that has left untaps the creature it last equipped (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "509eb51f-7813-465f-bb73-110861a2c141",
		Name:         "Cloak of the Philosopher",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(1, 1)},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}: Untap equipped creature.",
				Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
				Cost:    effects.ManaCost("{2}"),
				Effect:  effects.UntapAttachedHost,
			},
			effects.EquipAbility("{2}"),
		},
	})
}
