package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Genius Knows No Bounds — Scheme (Archenemy: Nicol Bolas, GAP7 batch f220,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, you may pay {X}. If you do, you gain X
//	 life and draw X cards."
//
// X is chosen, and the cost paid, as the ability resolves (CR 107.3); the life
// and the cards are one clause, life first (CR 608.2c).
//
// No simplification.
func init() {
	const name = "My Genius Knows No Bounds"
	effects.Register(effects.Spec{
		OracleID:     "ea35c675-a70a-4e17-be15-23fe0f32ef84",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — you may pay {X}; if you do, you gain X life and draw X cards",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPayX{
						Cost:  "{X}",
						Label: name,
						Buys:  "gain X life and draw X cards",
						Goal:  effects.XAsHighAsYouCan,
						Unit:  game.PayAmountCards,
						Then:  myGeniusPaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// myGeniusPaid is the paid branch: gain X life, then draw X cards. An on-disk
// key: never renamed, never reused.
var myGeniusPaid = effects.PayUnlessBranches("pay-unless/my-genius-knows-no-bounds-gain-and-draw",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if r.Number <= 0 {
			return nil
		}
		if err := (effects.GainLife{Amount: r.Number}).Apply(ctx); err != nil {
			return err
		}
		return effects.DrawCards{N: r.Number}.Apply(ctx)
	}, nil)
