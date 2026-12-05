package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Top-Secret Tunnel — Artifact — Contraption (Unstable, S82 GAP7 f150, #6479):
//
//	"Whenever you crank this Contraption, target creature can't be blocked this
//	 turn."
//
// A restriction on the target for the turn (Bessie's RestrictUntilEOT); it changes no characteristic.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ddafd669-3aab-4223-b04a-85ac1519988b",
		Name:         "Top-Secret Tunnel",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Top-Secret Tunnel", topSecretTunnelResolve), effects.TargetCreature("target creature")),
		},
	})
}

func topSecretTunnelResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.RestrictUntilEOT{Target: t.ID, Restrictions: game.CantBeBlocked, Label: "Top-Secret Tunnel — can't be blocked this turn"}.Apply(ctx)
}
