package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Team Spirit — Instant {2}{G} (Unglued, S82 GAP7 f270, #6479):
//
//	"Creatures target player's team controls get +1/+1 until end of turn."
//
// This table has no team play (PLAN.md: a four-player free-for-all, as
// OldD088TeammatesOf), so the target player's team is the player alone: the
// creatures that player controls as the spell resolves get +1/+1 (CR 611.2c).
// A target that has left the game resolves to nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "28a2976b-11ba-4e7d-9411-8ba968125203",
		Name:         "Team Spirit",
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok {
				return nil
			}
			return effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.ControlledByPlayer(t.ID)), Power: 1, Toughness: 1, Label: "Team Spirit — +1/+1"}.Apply(ctx)
		},
	})
}
