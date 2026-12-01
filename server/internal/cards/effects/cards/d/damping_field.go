package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Damping Field — Enchantment {2}{W} (Antiquities, S82 OLD b888, #5640):
//
//	"Players can't untap more than one artifact during their untap steps."
//
// Smoke's cap over artifacts: each player's untap step offers their tapped artifacts and takes at most one
// (CR 502.3); everything else untaps as normal.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6b2184ce-d6b1-411e-80ac-05a6e5993a39",
		Name:         "Damping Field",
		Completeness: effects.CompletenessFull,
		UntapCaps: []game.UntapCap{
			effects.CantUntapMoreThan("Damping Field — no more than one artifact", 1, effects.Artifact()),
		},
	})
}
