package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Axe of the Warmonger — Hero Artifact — Equipment (Hero's Path, S82 GAP6 batch e009, #6479):
//
//	"Equipped creature gets +2/+1 and has haste.
//	 Equip {2}"
//
// A layer 7c pump and a keyword grant read off the attachment, with the equip
// row (CR 702.6a, sorcery speed). The Hero card type changes nothing about the
// Equipment's rules here.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "daf52760-f6e8-4706-bc24-c350a26c48cb",
		Name:         "Axe of the Warmonger",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(2, 1), effects.GrantToAttached("haste")},
		Activated:    []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
