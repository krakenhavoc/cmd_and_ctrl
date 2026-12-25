package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Norn's Dominion — Plane — New Phyrexia (Planechase Anthology, S82 gap7, #6479):
//
//	"When you planeswalk away from Norn's Dominion, destroy each nonland
//	 permanent without a fate counter on it, then remove all fate counters from
//	 all permanents.
//	 Whenever chaos ensues, you may put a fate counter on target permanent."
//
// A plane (ADR 0216 §6). The first ability triggers as the plane leaves the
// face-up set (CR 901.11b; the harvester looks back at it), and runs as one
// instruction: the destruction is one simultaneous sweep of the nonland
// permanents that have no fate counter (CR 701.8), and only afterwards do the
// fate counters come off every permanent that has one, including those that
// survived. The chaos ability (CR 311.7) is the planar controller's optional
// counter on any permanent.
//
// No simplification.
func init() {
	const fate = "fate"
	hasFate := func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.Counters[fate] > 0 }
	effects.Register(effects.Spec{
		OracleID:     "9d58f647-3f83-4f65-a944-c6236db7c422",
		Name:         "Norn's Dominion",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepNonlandPermanents, How: game.SweepDestroy, Partial: true}},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithSweep(effects.WhenYouPlaneswalkAwayFromThis("Norn's Dominion — destroy each nonland permanent without a fate counter, then remove all fate counters from all permanents",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.DestroyAllMatching{Match: effects.And(effects.Not(effects.Land()), effects.Not(hasFate))}).Apply(ctx); err != nil {
						return err
					}
					for _, c := range g.BattlefieldCardsForEffect() {
						if n := c.Counters[fate]; n > 0 {
							if err := (effects.AddCounter{Target: c.InstanceID, Kind: fate, N: -n}).Apply(ctx.AsGroupMember()); err != nil {
								return err
							}
						}
					}
					return nil
				}), game.Sweep{Matches: game.SweepNonlandPermanents, How: game.SweepDestroy, Partial: true}),
			effects.Optional(effects.Targeting(effects.WheneverChaosEnsues("Norn's Dominion — you may put a fate counter on target permanent",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.AddCounter{Target: id, Kind: fate, N: 1}.Apply(ctx)
				}), effects.TargetPermanent("target permanent")),
				"Norn's Dominion — put a fate counter on the target permanent?"),
		},
	})
}
