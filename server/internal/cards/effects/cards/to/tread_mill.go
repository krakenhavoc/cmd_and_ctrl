package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tread Mill — Artifact — Contraption (Unstable, S82 GAP7 f150, #6479):
//
//	"Whenever you crank this Contraption, until end of turn, target creature
//	 gets +1/+2, gains vigilance, and becomes an artifact in addition to its
//	 other types."
//
// One effect, one timestamp: the layer 7c pump, the layer 6 vigilance and the layer 4 type-add, until end of turn (Applied Aeronautics' shape).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc77365f-bab0-4e20-9a3d-5ef067fc4c66",
		Name:         "Tread Mill",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Tread Mill", treadMillResolve), effects.TargetCreature("target creature")),
		},
	})
}

func treadMillResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.UntilEndOfTurn(ctx, t.ID, nil, "Tread Mill — +1/+2, vigilance, artifact",
		game.ModifyPTMod(1, 2), game.AddKeywordsMod("vigilance"), game.AddTypesMod("Artifact"))
}
