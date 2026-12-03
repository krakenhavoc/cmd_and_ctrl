package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hag of Noxious Nightmares — Creature — Hag Warlock {2}{B}, 2/2 (Alchemy
// Horizons: Baldur's Gate, S82 GAP7 f086, #6479):
//
//	"Warlocks you control have menace."
//
// Belligerent Sliver's layer-6 grant over a tribe you control: the Hag is a
// Warlock itself, so it has menace too, and the creature types are read
// through the layers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4ddb6c2c-876e-4e7c-b97d-90dd3c52930f",
		Name:         "Hag of Noxious Nightmares",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Warlock"}, YoursOnly: true}, "menace"),
		},
	})
}
