package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// No-Dachi — Artifact — Equipment {2} (Champions of Kamigawa, S82 OLD gap batch
// d115, #5603):
//
//	"Equipped creature gets +2/+0 and has first strike.
//	 Equip {3}"
//
// Amorphous Axe's pump (a layer 7c static read off the attachment) and Forebear's
// Blade's keyword grant, with the equip row (CR 702.6a, sorcery speed).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "417312f8-16ca-47a7-b991-906788691700",
		Name:         "No-Dachi",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(2, 0), effects.GrantToAttached("first strike")},
		Activated:    []effects.ActivatedAbility{effects.EquipAbility("{3}")},
	})
}
