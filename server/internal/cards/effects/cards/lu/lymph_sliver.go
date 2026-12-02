package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lymph Sliver — Creature — Sliver {4}{W}, 3/3 (Future Sight, S82, #5594):
//
//	"All Sliver creatures have absorb 1. (If a source would deal damage to a
//	 Sliver, prevent 1 of that damage.)"
//
// Absorb is CR 702.64a's static prevention. The Sliver is the one carrying the
// ability, but the printed line gives it to every Sliver creature on the
// battlefield, any controller's, so this is one prevention replacement over
// damage dealt to a Sliver (OldD088AbsorbAllSlivers), applied to each source's
// damage separately (CR 702.64b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3469de8-4bdb-42d4-9fc0-75fe31c3f6e5",
		Name:         "Lymph Sliver",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldD088AbsorbAllSlivers("Lymph Sliver", 1)},
	})
}
