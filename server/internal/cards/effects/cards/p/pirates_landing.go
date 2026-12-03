package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pirate's Landing — Sorcery {R} (Alchemy: The Lost Caverns of Ixalan, S82
// GAP7 batch f108, #6479):
//
//	"Draw a card. If mana from a Treasure was spent to cast this spell, seek
//	 a Pirate card instead."
//
// The payment record of the cast keeps the source kinds of the mana as a
// snapshot, so a Treasure that sacrificed itself to pay still counts. Then
// no card is drawn and the seek (seek.go, seam S7-03) finds one Pirate card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "14d06354-4827-41b4-a9b7-e1cd89dfaf40",
		Name:           "Pirate's Landing",
		Completeness:   effects.CompletenessFull,
		ReadsManaSpent: game.ReadsOwnPayment,
		Purpose:        game.Purpose{Draws: 1},
		OnResolve: effects.ResolveSteps(effects.Instruction(func(ctx *effects.Context) error {
			if ctx.ManaSpent().FromTreasure() {
				return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.HasSubtypeWord("Pirate") }}.Apply(ctx)
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		})),
	})
}
