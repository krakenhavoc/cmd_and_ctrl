package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Neural Network — Artifact — Contraption (Unstable, S82 GAP7 f148,
// #6479):
//
//	"Whenever you crank this Contraption, gain control of target creature
//	 an opponent controls with power less than or equal to the number of
//	 creature cards in its controller's graveyard until end of turn. Untap
//	 that creature. It gains haste until end of turn."
//
// The target is legal while its power is at most the creature cards in its
// controller's graveyard, as it is chosen and again as the trigger
// resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "276114c5-87bb-4279-ba74-230ac60c5411",
		Name:         "Neural Network",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WheneverYouCrankThis("Neural Network", neuralNetworkResolve), effects.TargetCreatureWithPowerAtMostItsControllersGraveyardCreatures()), effects.ForTargets(effects.ThreatensTarget(0))),
		},
	})
}

func neuralNetworkResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	if err := (effects.GainControl{Target: t.ID, Label: "Neural Network — gain control until end of turn"}).Apply(ctx); err != nil {
		return err
	}
	if err := (effects.UntapTarget{Target: t.ID}).Apply(ctx); err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"haste"}, Label: "Neural Network — haste"}.Apply(ctx)
}
