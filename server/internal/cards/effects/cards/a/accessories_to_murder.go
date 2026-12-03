package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Accessories to Murder — Artifact — Contraption (Unstable, S82 GAP7 f144,
// #6479):
//
//	"Whenever you crank this Contraption, target creature gets +X/+0 until
//	 end of turn, where X is the number of creatures you control."
//
// X is counted as the trigger resolves (CR 608.2h) and fixed then (CR
// 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fe6726a1-2aa9-492d-82f8-9e9b3125a991",
		Name:         "Accessories to Murder",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Accessories to Murder", accessoriesToMurderResolve), effects.TargetCreature("target creature")),
		},
	})
}

func accessoriesToMurderResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.BoostUntilEOT{Target: t.ID, Power: effects.CountYouControl(ctx, effects.Creature()), Label: "Accessories to Murder — +X/+0"}.Apply(ctx)
}
