package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spear of the General — Hero Artifact — Equipment (Hero's Path, S82 GAP6 batch e009, #6479):
//
//	"Equipped creature gets +2/+0 and has first strike.
//	 Equip {2}"
//
// A layer 7c pump and a keyword grant read off the attachment, with the equip
// row (CR 702.6a, sorcery speed). The Hero card type changes nothing about the
// Equipment's rules here.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8069ed10-2ee0-46df-9a69-4f4da65ba8d4",
		Name:         "Spear of the General",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(2, 0), effects.GrantToAttached("first strike")},
		Activated:    []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
