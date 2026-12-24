package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clever Combo — Sorcery {1}{G} (Unstable, S82 GAP7 f153, #6479):
//
//	"Search your library for a host card or a card with augment, reveal it,
//	 put it into your hand, then shuffle."
//
// A host card is one with the Host supertype; a card with augment is an
// augment card (F155HostOrHasAugment, Teacher's Pet's predicate). Finding
// nothing is allowed (CR 701.23b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f922fad8-1d98-48d1-a06c-d3d4c1408e69",
		Name:         "Clever Combo",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1, Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.SearchLibrary{
				Player:    item.Controller,
				Predicate: effects.F155HostOrHasAugment,
				Dest:      game.ZoneHand,
				Limit:     1,
				Reveal:    true,
				Shuffle:   true,
				Reason:    "Clever Combo — a host card or a card with augment, to your hand",
			}.Apply(ctx)
		},
	})
}
