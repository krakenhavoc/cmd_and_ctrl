package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Inflation Station — Artifact — Contraption (Unstable, S82 GAP7 f147,
// #6479):
//
//	"Whenever you crank this Contraption, target creature gets +3/+3 until
//	 end of turn."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6793afc6-33da-45cd-a607-45ef0f98a778",
		Name:         "Inflation Station",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Inflation Station", inflationStationResolve), effects.TargetCreature("target creature")),
		},
	})
}

func inflationStationResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.BoostUntilEOT{Target: t.ID, Power: 3, Toughness: 3, Label: "Inflation Station — +3/+3"}.Apply(ctx)
}
