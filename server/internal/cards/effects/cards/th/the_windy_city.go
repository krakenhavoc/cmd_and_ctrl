package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Windy City — Plane — Chicago (Unknown Event, S82 #6479):
//
//	"When you planeswalk here and at the beginning of your upkeep, put a
//	 flying counter on target nontoken creature you control without flying.
//	 Whenever chaos ensues, exile target creature with flying. For as long as
//	 it remains exiled, its owner may cast it by paying {2} rather than paying
//	 its mana cost.
//	 When you planeswalk away from The Windy City, remove all flying counters
//	 from all creatures."
//
// A plane (ADR 0216 §6). A flying counter is a keyword counter (CR 122.1b,
// game/keyword_counters.go), so the creature has flying while it carries one.
// The chaos exile is the cast-from-exile grant Airbend uses (a {2} cost
// override while the card stays exiled, its owner holding the permission) but
// not the AVATAR keyword action, so nothing that triggers on "airbend"
// triggers. The planeswalk-away trigger removes every flying counter from
// every creature, whoever controls it, as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "04491781-0e6a-4a30-a69f-db226702adfc",
		Name:         "The Windy City",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("The Windy City — put a flying counter on target nontoken creature you control without flying",
				effects.PutAFlyingCounterOnTheTarget),
				effects.TargetCreature("target nontoken creature you control without flying",
					effects.YouControl(), effects.Not(effects.IsTokenPredicate()), effects.WithoutKeyword("flying"))),
			effects.Targeting(effects.WheneverChaosEnsues("The Windy City — exile target creature with flying; its owner may cast it by paying {2} rather than its mana cost for as long as it remains exiled",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.ExileWithPermission{Target: id, CastOnly: true, WhileExiled: true, CostOverride: "{2}"}.Apply(ctx)
				}),
				effects.TargetCreature("target creature with flying", effects.HasKeyword("flying"))),
			effects.WhenYouPlaneswalkAwayFromThis("The Windy City — remove all flying counters from all creatures",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, c := range g.BattlefieldCardsForEffect() {
						n := c.Counters[game.CounterFlying]
						if n <= 0 || !c.IsCreature() {
							continue
						}
						if err := (effects.AddCounter{Target: c.InstanceID, Kind: game.CounterFlying, N: -n}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
