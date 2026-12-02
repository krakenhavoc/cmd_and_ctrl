package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lash of the Tyrant — Hero Artifact — Equipment (Hero's Path, S82 GAP6 batch e009, #6479):
//
//	"Equipped creature gets +1/+2 and has deathtouch.
//	 Equip {2}"
//
// A layer 7c pump and a keyword grant read off the attachment, with the equip
// row (CR 702.6a, sorcery speed). The Hero card type changes nothing about the
// Equipment's rules here.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0e4054d7-6e28-4936-8e4a-3761d74d6b15",
		Name:         "Lash of the Tyrant",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(1, 2), effects.GrantToAttached("deathtouch")},
		Activated:    []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
