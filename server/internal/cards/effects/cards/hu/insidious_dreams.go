package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Insidious Dreams — Instant {3}{B} (Torment, S82 gap d004, #5612):
//
//	"As an additional cost to cast this spell, discard X cards.
//	 Search your library for X cards, then shuffle and put those cards on top in any
//	 order."
//
// Firestorm's announced-X discard cost, and Congregation at Dawn's search that
// shuffles and leaves the found cards on top for the caster to arrange. The cards
// are any cards (a library with fewer finds what it has).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "4badd4e0-e5d7-4516-b220-cea2b02c79aa",
		Name:           "Insidious Dreams",
		Completeness:   effects.CompletenessFull,
		XMatters:       true,
		AdditionalCost: effects.DiscardXCost(),
		Purpose:        game.Purpose{SearchesLibrary: true, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			return effects.SearchLibrary{
				Player:   ctx.Controller(),
				Dest:     game.ZoneLibrary,
				ToTop:    true,
				Limit:    x,
				Shuffle:  true,
				Reason:   "Insidious Dreams — search for X cards",
				ThenTail: ctx.ItemTail(insidiousDreamsOrder),
			}.Apply(ctx)
		},
	})
}

// insidiousDreamsOrder is "put those cards on top in any order": the found cards
// are already on top and the caster arranges them. An on-disk key.
var insidiousDreamsOrder = effects.CardTail("then/s82-old-d004-insidious-dreams-order", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) < 2 {
		return nil
	}
	return effects.PutInLibraryInAnyOrder{
		Cards:     o.IDs,
		From:      game.ZoneLibrary,
		Placement: game.LibraryPlaceTop,
		Label:     "Insidious Dreams — put those cards on top in any order",
	}.Apply(ctx)
})
