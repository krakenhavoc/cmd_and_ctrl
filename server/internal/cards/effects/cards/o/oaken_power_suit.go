package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oaken Power Suit — Artifact — Contraption (Unstable, S82 GAP7 f148,
// #6479):
//
//	"Whenever you crank this Contraption, target creature gets +X/+X until
//	 end of turn, where X is the greatest power among creatures you
//	 control."
//
// X is read through the layers as the trigger resolves (CR 608.2h), the
// target's own power included, and fixed then (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8696b4a0-b8c3-43e5-a2d8-eba69677760d",
		Name:         "Oaken Power Suit",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Oaken Power Suit", oakenPowerSuitResolve), effects.TargetCreature("target creature")),
		},
	})
}

func oakenPowerSuitResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	x := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.IsCreature() {
			x = max(x, c.CurrentPower())
		}
	}
	return effects.BoostUntilEOT{Target: t.ID, Power: x, Toughness: x, Label: "Oaken Power Suit — +X/+X"}.Apply(ctx)
}
