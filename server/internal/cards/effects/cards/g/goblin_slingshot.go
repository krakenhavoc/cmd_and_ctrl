package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Slingshot — Artifact — Contraption (Unstable, S82 GAP7 f147,
// #6479):
//
//	"Whenever you crank this Contraption, creatures you control get +2/+0
//	 and gain trample until end of turn."
//
// The creatures are those you control as the trigger resolves, locked then
// (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "506e4511-2982-40d7-948d-4b3a7fb68640",
		Name:         "Goblin Slingshot",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Goblin Slingshot", goblinSlingshotResolve),
		},
	})
}

func goblinSlingshotResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	mine := effects.And(effects.Creature(), effects.YouControl())
	if err := (effects.BoostUntilEOT{Match: mine, Power: 2, Label: "Goblin Slingshot — +2/+0"}).Apply(ctx); err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{Match: mine, Keywords: []string{"trample"}, Label: "Goblin Slingshot — trample"}.Apply(ctx)
}
