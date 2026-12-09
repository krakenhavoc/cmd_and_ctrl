package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Far Out — Enchantment {2}{W} (Unfinity, S82 GAP10 seam S10-10, #6479):
//
//	"Rather than choose the indicated number of modes for spells and
//	 abilities you control, you may choose one or more modes. You can't
//	 choose any mode more than once."
//
// game/far_out.go: while you control it, every modal spell you cast and
// every modal ability you control may take its printed count or one or
// more different modes, up to all of them; a mode an opponent chooses for
// your spell is theirs to choose as printed. A spell that resolves with
// more modes than it was written for performs each of them, in printed
// order, each with its own targets.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:             "562b4a2f-6bf4-4ed1-8391-e6a6c1bfa21e",
		Name:                 "Far Out",
		Completeness:         effects.CompletenessFull,
		ChooseOneOrMoreModes: true,
	})
}
