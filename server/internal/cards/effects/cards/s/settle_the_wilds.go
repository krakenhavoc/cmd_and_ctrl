package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Settle the Wilds — Sorcery {2}{G} (Alchemy: Innistrad, S82 GAP7 batch
// f109, #6479):
//
//	"Seek a basic land card and put it onto the battlefield tapped. Then
//	 seek a permanent card with mana value equal to the number of lands
//	 you control."
//
// Two seeks in order (seek.go, seam S7-03). The land comes straight from
// the library onto the battlefield tapped (no hand, no search, no
// shuffle); the walk waits for its entry before the second seek counts
// the lands, so the new land is counted. The second seek puts a permanent
// card (any card that is not an instant or sorcery) into the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5e577d02-7a58-4cdf-b155-8f0441c0ae09",
		Name:         "Settle the Wilds",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1, Tutors: 1},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.S82F109SeekOnto(ctx, ctx.Controller(), func(c game.Card) bool {
					return c.IsLand() && c.HasSupertype("basic")
				}, 1, game.ZoneEntryOptions{Tapped: true})
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				lands := ctx.Game.CountControlledMatchingForEffect(ctx.Controller(), game.PermanentQuery{Types: []string{"land"}})
				return effects.Seek{N: 1, Match: func(c game.Card) bool {
					return c.IsPermanent() && c.ManaValue() == lands
				}}.Apply(ctx)
			}),
		),
	})
}
