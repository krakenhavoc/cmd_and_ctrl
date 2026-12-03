package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Treetop Warden — Creature — Elf Warrior {1}{G}, 2/2 (Arena Beta, S82 gap7 f084, #6479):
//
//	(no rules text)
//
// A vanilla body; the cost, types and body ride game.Card from Scryfall,
// so the Spec is the key and the name.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8bb63574-6e8e-499b-8e61-843f06b19313",
		Name:         "Treetop Warden",
		Completeness: effects.CompletenessFull,
	})
}
