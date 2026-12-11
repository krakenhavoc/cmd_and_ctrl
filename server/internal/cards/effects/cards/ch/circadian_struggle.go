package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Circadian Struggle — Instant {4}{G/U}{G/U} (Alchemy: Lorwyn Eclipsed, S82
// GAP7 f121, #6479):
//
//	"Vivid — Seek X cards that each share a color with one or more permanents
//	 you control, where X is the number of colors among permanents you control.
//	 For each color among permanents you control, those cards perpetually gain
//	 "This spell costs {1} less to cast.""
//
// X and the colours are counted as the spell resolves, and the cards are
// sought one after the other (S7-03), each sharing a colour with a permanent
// you control; a colourless card shares none. Each card found gets one {1}
// cost reduction for every colour (S7-04, game/perpetual_cost.go). With no
// coloured permanent X is 0 and nothing happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82cb6351-58db-462d-a49b-ad365f19f1ec",
		Name:         "Circadian Struggle",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			g := ctx.Game
			colors := effects.ColorsAmongPermanentsYouControl(g, item.Controller)
			x := len(colors)
			if x == 0 {
				return nil
			}
			shares := func(c game.Card) bool {
				for _, col := range colors {
					if c.HasColor(col) {
						return true
					}
				}
				return false
			}
			ids := effects.SeekPick(ctx, item.Controller, shares, x)
			if len(ids) == 0 {
				return nil
			}
			if err := g.TakeFromLibraryToHandKeyedForEffect(item.Controller, ids, game.KeyedTail{}); err != nil {
				return err
			}
			for _, id := range ids {
				mods := make([]game.Mod, x)
				for i := range mods {
					mods[i] = game.PerpetualCostLessMod(1)
				}
				if err := effects.PerpetuallyModifyCard(ctx, id, mods...); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
