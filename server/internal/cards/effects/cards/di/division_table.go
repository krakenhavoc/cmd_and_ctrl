package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Division Table — Artifact — Contraption (Unstable, S82 GAP7 f145, #6479):
//
//	"Whenever you crank this Contraption, target player loses 2 life."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a96636d9-e7ae-40e1-a135-734a3dbbfa04",
		Name:         "Division Table",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Division Table", divisionTableResolve), effects.TargetPlayer("target player")),
		},
	})
}

func divisionTableResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	return g.ChangePlayerLifeForEffect(ctx.Source(), t.ID, -2)
}
