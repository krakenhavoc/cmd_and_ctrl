package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Proper Laboratory Attire — Artifact — Equipment {1} (Unstable, S82 gap8
// g024, seam S8-12, #6479):
//
//	"Equipped creature gets +2/+1 and has protection from die rolls.
//	 (Nothing that lets a player roll a die can block, target, deal damage
//	 to, or attach to equipped creature.)
//	 Equip {2}"
//
// "Protection from die rolls" is game.ProtectionQualityDieRolls: a source
// whose rules text instructs a player to roll a die (CR 706.1), read off its
// oracle text through its oracle ID (S8-12), so a copy of a die-roller is
// one too. CR 702.16 does the rest: it can't be blocked by, targeted by,
// dealt damage by, or enchanted or equipped by such a source.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "073678c4-bde9-4e7e-84ec-5284092d1d40",
		Name:         "Proper Laboratory Attire",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.PumpAttached(2, 1),
			effects.GrantToAttached("protection from die rolls"),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
