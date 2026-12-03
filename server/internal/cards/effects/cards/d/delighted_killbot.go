package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Delighted Killbot — Artifact Creature — Killbot {2}, 2/1 (Unstable, S82 gap7 f081, #6479):
//
//	(no rules text)
//
// A vanilla body; the cost, types and body ride game.Card from Scryfall,
// so the Spec is the key and the name.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9881b8b6-2e0a-492e-a1d1-40a087158784",
		Name:         "Delighted Killbot",
		Completeness: effects.CompletenessFull,
	})
}
