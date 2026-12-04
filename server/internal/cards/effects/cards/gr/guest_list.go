package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Guest List — Artifact — Contraption (Unstable, S82 GAP7 f147, #6479):
//
//	"Whenever you crank this Contraption, target creature gets -X/-X until
//	 end of turn, where X is the number of creature cards in its
//	 controller's graveyard."
//
// X is counted in the graveyard of the target's controller as the trigger
// resolves (CR 608.2h) and fixed then (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "78b96bf9-ef68-4bdc-baf0-0f21ec973b35",
		Name:         "Guest List",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Guest List", guestListResolve), effects.TargetCreature("target creature")),
		},
	})
}

func guestListResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	controller, ok := effects.ControllerOfTarget(ctx, t.ID)
	if !ok {
		return nil
	}
	x := len(effects.GraveyardIDs(g, controller, func(c game.Card) bool { return c.IsCreature() }))
	return effects.BoostUntilEOT{Target: t.ID, Power: -x, Toughness: -x, Label: "Guest List — -X/-X"}.Apply(ctx)
}
