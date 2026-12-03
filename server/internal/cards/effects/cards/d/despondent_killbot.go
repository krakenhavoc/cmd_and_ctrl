package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Despondent Killbot — Artifact Creature — Killbot {2}, 2/1 (Unstable, S82 gap7 f082, #6479):
//
//	(no rules text)
//
// A vanilla body; the cost, types and body ride game.Card from Scryfall,
// so the Spec is the key and the name.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "37d93951-eecf-4114-a968-92457ce667a7",
		Name:         "Despondent Killbot",
		Completeness: effects.CompletenessFull,
	})
}
