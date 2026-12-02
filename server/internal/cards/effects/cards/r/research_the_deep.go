package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Research the Deep — Sorcery {1}{U} (Morningtide, #5592):
//
//	"Draw a card. Clash with an opponent. If you win, return Research the Deep to its
//	 owner's hand. (Each clashing player reveals the top card of their library, then
//	 puts that card on their choice of the top or bottom. A player wins if their card
//	 had a greater mana value.)"
//
// The draw, then the clash of Release the Ants, whose win marks the resolving spell
// so that its card goes to its owner's hand (OldD060ClashWonReturnSpell).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "02f35851-c1be-4162-a6f8-7897325555a7",
		Name:         "Research the Deep",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if err := (effects.DrawCards{N: 1}).Apply(ctx); err != nil {
				return err
			}
			return effects.OldD060ClashThenReturnSpell(ctx)
		},
	})
}
