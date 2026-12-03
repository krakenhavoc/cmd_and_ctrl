package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bounty of the Deep — Sorcery {2}{U} (Jumpstart: Historic Horizons, S82
// GAP7 batch f105, #6479):
//
//	"If you have no land cards in your hand, seek a land card and a nonland
//	 card. Otherwise, seek two nonland cards."
//
// The hand is read as the spell resolves, with Bounty itself on the stack
// and not in it (CR 608.2h). Each seek (seek.go, seam S7-03) is its own
// random pick, so the land and the nonland card are different cards.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b13c23f2-ef59-4ea8-b3e9-e462868e46d6",
		Name:         "Bounty of the Deep",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
				if p != nil && p.Hand != nil {
					for _, c := range p.Hand.Cards {
						if c.IsLand() {
							return effects.Seek{N: 2, Match: effects.SeekNonland}.Apply(ctx)
						}
					}
				}
				if err := (effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsLand() }}).Apply(ctx); err != nil {
					return err
				}
				return effects.Seek{N: 1, Match: effects.SeekNonland}.Apply(ctx)
			}),
		),
	})
}
