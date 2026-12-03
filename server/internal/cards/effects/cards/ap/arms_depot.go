package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Arms Depot — Artifact — Contraption (Unstable, S82 GAP7 f144, #6479):
//
//	"Whenever you crank this Contraption, put two +1/+1 counters on target
//	 creature."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c084930c-ce06-4c6c-93bd-59e92372e3ae",
		Name:         "Arms Depot",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Arms Depot", armsDepotResolve), effects.TargetCreature("target creature")),
		},
	})
}

func armsDepotResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 2}.Apply(ctx)
}
