package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Get a Life — Instant {W} (Unglued, S82 GAP7 f269, #6479):
//
//	"Target player and each of that player's teammates exchange life totals."
//
// This table has no team play (PLAN.md: a four-player free-for-all, as
// OldD088TeammatesOf), so the target player has no teammates and nobody's
// life total changes: the spell targets a player and resolves doing nothing
// more. A player's life total is not exchanged with itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2698465c-5171-4710-acb0-4aaceccfcc18",
		Name:         "Get a Life",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, _ *effects.Context) error {
			// The target's teammates are OldD088TeammatesOf: nobody, so no life total
			// is exchanged and nothing changes.
			return nil
		},
	})
}
