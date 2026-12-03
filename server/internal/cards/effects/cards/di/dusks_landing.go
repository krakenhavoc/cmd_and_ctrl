package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dusk's Landing — Sorcery {B} (Alchemy: The Lost Caverns of Ixalan, S82
// GAP7 batch f108, #6479):
//
//	"Draw a card. If an opponent lost life this turn and you gained life this
//	 turn, seek two Vampire cards instead."
//
// Both halves of the condition are read as the spell resolves, from the turn
// tally: some opponent lost life this turn (CR 119.3) and the caster gained
// life this turn. Then no card is drawn; two seeks (seek.go, seam S7-03)
// find two different Vampire cards.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2bdb2495-cc67-4750-a300-7881b0346514",
		Name:         "Dusk's Landing",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		OnResolve: effects.ResolveSteps(effects.Instruction(func(ctx *effects.Context) error {
			me := ctx.Controller()
			if effects.OpponentLifeLostThisTurn(ctx.Game, me) > 0 && effects.B15LifeGainedThisTurn(ctx.Game, me) > 0 {
				return effects.Seek{N: 2, Match: func(c game.Card) bool { return c.HasSubtypeWord("Vampire") }}.Apply(ctx)
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		})),
	})
}
