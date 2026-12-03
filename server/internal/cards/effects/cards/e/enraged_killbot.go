package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Enraged Killbot — Artifact Creature — Killbot {2}, 2/1 (Unstable, S82 gap7 f082, #6479):
//
//	(no rules text)
//
// A vanilla body; the cost, types and body ride game.Card from Scryfall,
// so the Spec is the key and the name.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b727b99b-7d33-4c94-9897-f35aa0ed58fe",
		Name:         "Enraged Killbot",
		Completeness: effects.CompletenessFull,
	})
}
