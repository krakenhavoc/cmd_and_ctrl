package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Patchwork Gnomes — Artifact Creature — Gnome {3} 2/1 (Modern Horizons 2, S82 older-set gap c005, #5501):
//
//	"Discard a card: Regenerate this creature."
//
// Viashino Skeleton's regeneration row with the discard as the whole cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00ad27a1-9162-408d-ac75-970e45d7e06c",
		Name:         "Patchwork Gnomes",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			effects.S82OldB510RegenerateRow("Discard a card: Regenerate this creature.", effects.DiscardACard()),
		},
	})
}
