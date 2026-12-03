package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shrine Keeper — Creature — Human Cleric {W}{W}, 2/2 (Arena Beta, S82 gap7 f084, #6479):
//
//	(no rules text)
//
// A vanilla body; the cost, types and body ride game.Card from Scryfall,
// so the Spec is the key and the name.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3319f74-1771-4679-bdad-0ab4b34e9106",
		Name:         "Shrine Keeper",
		Completeness: effects.CompletenessFull,
	})
}
