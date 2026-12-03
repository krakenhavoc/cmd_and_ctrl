package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Applied Aeronautics — Artifact — Contraption (Unstable, S82 GAP7 f144,
// #6479):
//
//	"Whenever you crank this Contraption, until end of turn, target creature
//	 gets +1/+0, gains flying, and becomes an artifact in addition to its
//	 other types."
//
// One effect, one timestamp: the layer 7c pump, the layer 6 flying and the
// layer 4 type-add, until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e2266f74-56cc-469f-893b-6aedd63873bd",
		Name:         "Applied Aeronautics",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Applied Aeronautics", appliedAeronauticsResolve), effects.TargetCreature("target creature")),
		},
	})
}

func appliedAeronauticsResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.UntilEndOfTurn(ctx, t.ID, nil, "Applied Aeronautics — +1/+0, flying, artifact",
		game.ModifyPTMod(1, 0), game.AddKeywordsMod("flying"), game.AddTypesMod("Artifact"))
}
