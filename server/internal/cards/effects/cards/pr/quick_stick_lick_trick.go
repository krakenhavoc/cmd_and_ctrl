package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quick-Stick Lick Trick — Artifact — Contraption (Unstable, S82 GAP7
// f148, #6479):
//
//	"Whenever you crank this Contraption, target creature gets +1/+1 and
//	 gains lifelink until end of turn."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4877c6ac-9381-4c8c-9f7d-145fc685074d",
		Name:         "Quick-Stick Lick Trick",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Quick-Stick Lick Trick", quickStickLickTrickResolve), effects.TargetCreature("target creature")),
		},
	})
}

func quickStickLickTrickResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	if err := (effects.BoostUntilEOT{Target: t.ID, Power: 1, Toughness: 1, Label: "Quick-Stick Lick Trick — +1/+1"}).Apply(ctx); err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"lifelink"}, Label: "Quick-Stick Lick Trick — lifelink"}.Apply(ctx)
}
