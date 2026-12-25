package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cat Café — Plane — Amsterdam (Unknown Event playtest, GAP7 seam S7-02; S82
// GAP7 batch f194, #6479):
//
//	"When you planeswalk here and at the beginning of your upkeep, create a
//	 Food token.
//	 Whenever you gain life, put that many +1/+1 counters on target creature
//	 you control. It gains trample until end of turn.
//	 Whenever chaos ensues, create an X/X red Cat creature token with haste,
//	 where X is the greatest number of counters on a permanent you control."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The life-gain
// trigger is one per life-gain event, with the amount read off the event
// ("that many"); its target is chosen as it goes on the stack and re-checked as
// it resolves. X is the largest total of counters of every kind on one
// permanent the controller controls, read as the chaos ability resolves.
//
// No simplification.
func init() {
	food := effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Cat Café — create a Food token",
		effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1}))
	gain := effects.Targeting(
		effects.WhenYouGainLifeOnly(effects.On(game.EventChangeLife, effects.YouGainedLife,
			"Cat Café — put that many +1/+1 counters on target creature you control; it gains trample until end of turn",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := effects.FirstLegalBattlefieldTarget(ctx)
				if id == uuid.Nil {
					return nil
				}
				if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: ctx.Trigger().Event.Amount}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"trample"}, Label: "Cat Café — trample"}.Apply(ctx)
			})),
		effects.TargetCreature("target creature you control", effects.YouControl()))
	chaos := effects.WheneverChaosEnsues("Cat Café — create an X/X red Cat creature token with haste, where X is the greatest number of counters on a permanent you control",
		func(g *game.Game, item *game.StackItem) error {
			x := effects.GreatestCountersOnAPermanent(g, item.Controller)
			return effects.CreateToken{Template: effects.F194CatToken(x), N: 1}.Apply(effects.NewContext(g, item))
		})
	effects.Register(effects.Spec{
		OracleID:     "5a930dfc-0ab2-4b36-a11e-57f5e92e627e",
		Name:         "Cat Café",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{food, gain, chaos},
	})
}
