package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hypnotic Swirly Disc — Artifact — Contraption (Unstable, S82 GAP7 f147,
// #6479):
//
//	"Whenever you crank this Contraption, target player mills X cards,
//	 where X is the number of creatures you control."
//
// X is counted as the trigger resolves (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "90dedce1-087c-44c5-b62c-cbf1ecf92cfa",
		Name:         "Hypnotic Swirly Disc",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Hypnotic Swirly Disc", hypnoticSwirlyDiscResolve), effects.TargetPlayer("target player")),
		},
	})
}

func hypnoticSwirlyDiscResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	return effects.MillCards{Player: t.ID, N: effects.CountYouControl(ctx, effects.Creature())}.Apply(ctx)
}
