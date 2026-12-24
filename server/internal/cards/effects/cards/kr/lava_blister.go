package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lava Blister — Sorcery {1}{R} (Odyssey, S82 gap batch d015, #5613):
//
//	"Destroy target nonbasic land unless its controller has Lava Blister deal 6
//	 damage to them."
//
// The land's controller is asked as the spell resolves (OldD015LavaBlister): a
// "yes" is 6 damage from the spell to them and the land stays, a "no" destroys
// the land. The target is a nonbasic land as it is chosen and again as it
// resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3260bede-d78d-41a6-8fe1-95ce14a2ba8c",
		Name:         "Lava Blister",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{DamagesUntargetedPlayer: true},
		Targets:      effects.TargetPermanent("target nonbasic land", effects.NonbasicLand()),
		OnResolve:    effects.OldD015LavaBlister,
	})
}
