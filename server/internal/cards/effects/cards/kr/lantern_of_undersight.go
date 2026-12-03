package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lantern of Undersight — Artifact {1} (Mystery Booster 2 playtest, S82 gap7
// f040, #6479):
//
//	"You draw cards from the bottom of your library instead of the top of your
//	 library."
//
// The engine's draw-from-bottom declaration (River Song's), read from the
// battlefield while the artifact is there (carddef DrawsFromBottom).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5255bad8-23a8-4ec5-860f-b44ca88a5536",
		Name:            "Lantern of Undersight",
		Completeness:    effects.CompletenessFull,
		DrawsFromBottom: true,
	})
}
