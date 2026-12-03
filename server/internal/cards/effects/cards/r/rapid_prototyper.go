package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rapid Prototyper — Artifact — Contraption (Unstable, S82 GAP7 f148,
// #6479):
//
//	"Whenever you crank this Contraption, create an X/X colorless Construct
//	 artifact creature token, where X is the number of artifacts you
//	 control."
//
// X is counted as the trigger resolves, before the token exists (CR
// 608.2h), so the Prototyper itself counts and the new Construct does
// not; the token's size is fixed as it is created. With no artifact it is
// 0/0 and dies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2b60648f-223a-4da7-9cf5-368614e79b5d",
		Name:         "Rapid Prototyper",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Rapid Prototyper", rapidPrototyperResolve),
		},
	})
}

func rapidPrototyperResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	x := effects.CountYouControl(ctx, effects.Artifact())
	tmpl := effects.TokenCard("0/0 colorless Construct artifact")
	tmpl.Power, tmpl.Toughness = x, x
	return effects.CreateToken{Template: tmpl, N: 1}.Apply(ctx)
}
