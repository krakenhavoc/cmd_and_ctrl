package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thoughtweft's Call — Sorcery {W} (Alchemy: Lorwyn Eclipsed, S82 GAP7 f122,
// #6479):
//
//	"Choose one —
//	 • Seek a Kithkin card. At the beginning of the next end step, if that
//	   card is in your hand, exile it.
//	 • Creature cards in your hand perpetually get +1/+1."
//
// The first bullet seeks (S7-03, a random Kithkin card from the library to
// the hand) and schedules a delayed trigger naming that card; at the end step
// it exiles the card only if it is in its owner's hand then. A seek that
// finds nothing schedules nothing. The second bullet gives every creature
// card in the hand as it resolves a perpetual +1/+1 (S7-04).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8d26b34f-2416-465c-bef1-a2511dc311d0",
		Name:         "Thoughtweft's Call",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Modes: effects.ChooseOne(
			effects.ModeDoing("Seek a Kithkin card. At the beginning of the next end step, if that card is in your hand, exile it.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					kithkin := ctx.TextSubtype("Kithkin")
					ids := effects.SeekPick(ctx, ctx.Controller(), func(c game.Card) bool { return c.HasSubtype(kithkin) }, 1)
					if len(ids) == 0 {
						return nil
					}
					if err := ctx.Game.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, game.KeyedTail{}); err != nil {
						return err
					}
					return effects.ScheduleDelayedTrigger{
						Label: "Thoughtweft's Call — exile that card if it is in your hand",
						Cards: ids,
						Body:  effects.Gap7F122ExileIfInHandBody,
					}.Apply(ctx)
				}),
			effects.ModeDoing("Creature cards in your hand perpetually get +1/+1.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.Gap7F122CreatureCardsInHandGrow(ctx, ctx.Controller(), 1, 1)
				}),
		),
	})
}
