package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Traverse Valley — Sorcery {G} (Alchemy: Bloomburrow, S82 GAP9 h022):
//
//	"Kicker—Forage. (You may forage as you cast this spell. To forage,
//	 exile three cards from your graveyard or sacrifice a Food.)
//	 Seek a nonbasic land card. If this spell was kicked, put that card
//	 onto the battlefield tapped."
//
// S9-12's exclusive optional costs: "Kicker—Forage" is one kicker paid
// one of forage's two ways (CR 701.61a), declared as two kicker costs in
// one exclusive group (effects.KickerForage), so an announcement pays at
// most one; either makes the spell kicked and records the forage. The
// seek reads the kicker at resolution (CR 702.33d): into the hand, or
// onto the battlefield tapped.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "6fe8ffff-29bc-451f-805f-ddf599e0d76d",
		Name:          "Traverse Valley",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Lands: 1},
		OptionalCosts: effects.KickerForage(),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			seek := effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsLand() && !effects.IsBasicLand(c) }}
			if ctx.WasKicked() {
				seek.Dest, seek.Tapped = game.ZoneBattlefield, true
			}
			return seek.Apply(ctx)
		},
	})
}
