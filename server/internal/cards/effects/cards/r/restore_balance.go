package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Restore Balance — Sorcery (no mana cost) (Time Spiral, #5596):
//
//	"Suspend 6—{W}
//	 Each player chooses a number of lands they control equal to the number of
//	 lands controlled by the player who controls the fewest, then sacrifices the
//	 rest. Players sacrifice creatures and discard cards the same way."
//
// Balance in Restore Balance's own order (RestoreBalanceSteps): lands, then
// creatures, then cards in hand, each step reading every player's count as it
// begins, each player over the fewest giving up the difference of their own
// choice, in APNAP order (CR 101.4). With no mana cost it can be cast only
// through suspend (CR 702.62a), which is the keyword's two numbers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "ca79d130-6387-47b0-bde8-f45dd93f9221",
		Name:           "Restore Balance",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Suspend(6, "{W}")},
		Purpose: game.Purpose{
			Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepSacrifice, Partial: true},
		},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.Do(effects.RestoreBalanceSteps()...)(ctx.Game, item)
		},
	})
}
