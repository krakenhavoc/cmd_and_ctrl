package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Head Banger — Artifact — Contraption (Unstable, S82 GAP7 f147, #6479):
//
//	"Whenever you crank this Contraption, target creature must be blocked
//	 this turn if able."
//
// A must-be-blocked requirement pinned to that creature for the turn
// (BlockRequirementUntilEOT, CR 509.1c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f346a4d9-28fe-4fbb-85e1-567e787f84fc",
		Name:         "Head Banger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Head Banger", headBangerResolve), effects.TargetCreature("target creature")),
		},
	})
}

func headBangerResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.BlockRequirementUntilEOT{Target: t.ID, Kind: game.BlockRequirementMustBeBlocked, Label: "Head Banger — must be blocked"}.Apply(ctx)
}
