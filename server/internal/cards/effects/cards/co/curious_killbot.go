package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Curious Killbot — Artifact Creature — Killbot {2}, 2/1 (Unstable, S82 gap7 f081, #6479):
//
//	(no rules text)
//
// A vanilla body; the cost, types and body ride game.Card from Scryfall,
// so the Spec is the key and the name.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9cf6215-95fc-4058-97b0-14751d1c949e",
		Name:         "Curious Killbot",
		Completeness: effects.CompletenessFull,
	})
}
