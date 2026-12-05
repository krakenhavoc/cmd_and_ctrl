package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Turbo-Thwacking Auto-Hammer — Artifact — Contraption (Unstable, S82 GAP7 f150, #6479):
//
//	"Whenever you crank this Contraption, target creature gains double strike
//	 until end of turn."
//
// A layer 6 keyword grant until end of turn on the target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0dcc0317-bab6-4600-a7bc-2c190394fbcc",
		Name:         "Turbo-Thwacking Auto-Hammer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Turbo-Thwacking Auto-Hammer", turboThwackingResolve), effects.TargetCreature("target creature")),
		},
	})
}

func turboThwackingResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"double strike"}, Label: "Turbo-Thwacking Auto-Hammer — double strike"}.Apply(ctx)
}
