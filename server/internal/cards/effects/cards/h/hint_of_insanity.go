package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hint of Insanity — Sorcery {2}{B} (Odyssey, S82 gap batch d014, #5613):
//
//	"Target player reveals their hand. That player discards all nonland cards
//	 with the same name as another card in their hand."
//
// The hand is revealed to the table, then every nonland card whose name appears
// on two or more cards of the hand is discarded as one batch, all of each pair
// or set. Lands, and cards with a name of their own in the hand, stay. A target
// that has become illegal makes the spell fizzle (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4db59824-6bcb-4707-977b-0ff699d8662b",
		Name:         "Hint of Insanity",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldD014RevealAndDiscardDuplicates(ctx.Game, item)
		},
	})
}
