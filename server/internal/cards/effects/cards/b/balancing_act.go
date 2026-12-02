package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Balancing Act — Sorcery {2}{W}{W} (Odyssey, S82 gap batch d010, #5613):
//
//	"Each player chooses a number of permanents they control equal to the number
//	 of permanents controlled by the player who controls the fewest, then
//	 sacrifices the rest. Each player discards cards the same way."
//
// Balance's balancing step over permanents, then over cards in hand. The counts
// are taken as each step begins, and each player who has more than the fewest
// chooses which to lose (CR 101.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4c68282b-776f-463a-9652-f611538c53ee",
		Name:         "Balancing Act",
		Completeness: effects.CompletenessFull,
		Purpose: game.Purpose{
			Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepSacrifice, Partial: true},
		},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.Do(effects.OldD010BalancingActSteps()...)(ctx.Game, item)
		},
	})
}
