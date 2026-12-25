package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sky Deck — Plane — Chicago (Unknown Event, S82 #6479):
//
//	"Whenever you planeswalk here, at the beginning of your upkeep, or
//	 whenever chaos ensues, put a glass counter on up to one target nonland
//	 permanent.
//	 When you planeswalk away from here, destroy all permanents with glass
//	 counters on them."
//
// A plane (ADR 0216 §6). The first ability is ONE trigger with three
// conditions (WhenYouPlaneswalkToThisAtYourUpkeepOrWheneverChaosEnsues). A
// glass counter is a counter with no rule of its own (CR 122.1), a free-form
// kind like the player counters. The second is the planeswalk-away trigger
// (CR 901.11b) sweeping every permanent whose counters hold glass, whoever
// controls it; indestructible permanents survive, as in every destroy-all.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8baa42cf-32bc-4d1f-b4bd-02a4fce376c4",
		Name:         "Sky Deck",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepDestroy, Partial: true}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouPlaneswalkToThisAtYourUpkeepOrWheneverChaosEnsues("Sky Deck — put a glass counter on up to one target nonland permanent",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetCard {
							return effects.AddCounter{Target: t.ID, Kind: "glass", N: 1}.Apply(ctx)
						}
					}
					return nil
				}),
				effects.TargetPermanent("up to one target nonland permanent", effects.Nonland()).WithCount(0, 1)),
			effects.TriggerWithSweep(effects.WhenYouPlaneswalkAwayFromThis("Sky Deck — destroy all permanents with glass counters on them",
				effects.Do(effects.DestroyAllMatching{Match: effects.WithCounterOnIt("glass")})), game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepDestroy, Partial: true}),
		},
	})
}
