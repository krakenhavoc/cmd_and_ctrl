package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Imi Statue — Artifact {3} (Champions of Kamigawa, #5603):
//
//	"Players can't untap more than one artifact during their untap steps."
//
// Smoke's cap (ADR 0070, CR 502.3) over artifacts instead of creatures: each
// player's untap step offers their tapped artifacts and takes at most one.
// Other permanents untap as normal.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1201520a-d76a-4c8a-be5c-ff37ffd2c024",
		Name:         "Imi Statue",
		Completeness: effects.CompletenessFull,
		UntapCaps: []game.UntapCap{
			effects.CantUntapMoreThan("Imi Statue — no more than one artifact", 1, effects.Artifact()),
		},
	})
}
