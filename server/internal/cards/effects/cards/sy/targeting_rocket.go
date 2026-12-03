package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Targeting Rocket — Artifact — Contraption (Unstable, S82 GAP7 f150, #6479):
//
//	"Whenever you crank this Contraption, target creature blocks this turn if
//	 able."
//
// A block requirement for the turn on the target (Provoke's BlockRequirementUntilEOT); the target is chosen as the trigger goes on the stack and re-checked as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4d98a9ba-dcdc-471d-99dd-d21ef751c1f5",
		Name:         "Targeting Rocket",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Targeting Rocket", targetingRocketResolve), effects.TargetCreature("target creature")),
		},
	})
}

func targetingRocketResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.BlockRequirementUntilEOT{Target: t.ID, Kind: game.BlockRequirementBlocks, Label: "Targeting Rocket — blocks this turn if able"}.Apply(ctx)
}
