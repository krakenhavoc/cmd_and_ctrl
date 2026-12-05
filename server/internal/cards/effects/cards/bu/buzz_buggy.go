package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Buzz Buggy — Artifact — Contraption (Unstable, S82 GAP7 f145, #6479):
//
//	"Whenever you crank this Contraption, target creature gets +2/+0 and
//	 gains trample until end of turn."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dcde16e9-9fdd-42cb-9354-f7638fa5eef7",
		Name:         "Buzz Buggy",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Buzz Buggy", buzzBuggyResolve), effects.TargetCreature("target creature")),
		},
	})
}

func buzzBuggyResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	if err := (effects.BoostUntilEOT{Target: t.ID, Power: 2, Label: "Buzz Buggy — +2/+0"}).Apply(ctx); err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"trample"}, Label: "Buzz Buggy — trample"}.Apply(ctx)
}
