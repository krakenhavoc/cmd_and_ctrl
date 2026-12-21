package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pet Project — Artifact — Contraption (Unstable, S82 GAP7 f148, #6479):
//
//	"Whenever you crank this Contraption, put target creature card from an
//	 opponent's graveyard onto the battlefield under your control."
//
// The creature enters under the trigger's controller, not its owner, and
// is the target as it is chosen and again as the trigger resolves (CR
// 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9eb767ec-9770-4401-bc41-071a16187ed8",
		Name:         "Pet Project",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #7071: the pick is reanimated, whoever owns the graveyard.
			effects.TriggerWithPurpose(effects.Targeting(effects.WheneverYouCrankThis("Pet Project", petProjectResolve),
				effects.TargetCardInGraveyard("target creature card from an opponent's graveyard", effects.Creature(), effects.Not(effects.YouOwn()))), effects.ForTargets(effects.Reanimates(0))),
		},
	})
}

func petProjectResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield, Controller: ctx.Controller()}.Apply(ctx)
}
