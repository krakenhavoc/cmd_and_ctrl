package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Yuma, Plant Parent — Legendary Creature — Human Ranger {3}{G}{G}, 3/4
// (Unknown Event playtest, gap7 f046, #6479):
//
//	"When Yuma enters, create Kirri, a legendary 4/2 green Plant Warrior
//	 creature token.
//	 Whenever one or more counters are put on Yuma, put that many of those
//	 counters on Kirri.
//	 Landfall — Whenever a land you control enters, put a +1/+1 counter on
//	 target creature."
//
// Kirri is linked to the Yuma object that made it (Card.CreatedWith, CR
// 607.1d), so a second Yuma's Kirri is not this one's and a Yuma that left
// and came back has none. "One or more counters are put" is one trigger per
// placement event (one kind of counter each, CR 122.6), with the delta the
// event's amount above its count before; the same number and kind go on
// Kirri, if it is still on the battlefield. Counters put on Kirri do not
// trigger Yuma. The landfall counter has a target chosen as the trigger goes
// on the stack.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "444648d5-1109-4a10-b8a4-ceb09e8cab86",
		Name:         "Yuma, Plant Parent",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Yuma, Plant Parent — create Kirri, a legendary 4/2 green Plant Warrior creature token",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ref, ok := ctx.SourceRef()
					if !ok {
						return nil
					}
					return g.CreateTokensKeyedForEffect(game.TokenCreation{
						Controller: item.Controller,
						Source:     item.SourceCardID,
						Groups: []game.TokenGroup{{
							Template:    ctx.TextToken(effects.TokenCard("4/2 green Legendary Plant Warrior named Kirri")),
							Count:       1,
							CreatedWith: game.PermissionCardRef(ref),
						}},
					}, game.KeyedTail{})
				}),
			effects.CountersOnSelfOnly(effects.On(game.EventCounterPlaced, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Target == source.InstanceID && ev.Label != "" && effects.B33CountersPlacedDelta(ev, ev.Label, g) > 0
			}, "Yuma, Plant Parent — put that many of those counters on Kirri",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ev := item.Trigger.Event
					n := max(0, ev.Amount-g.CounterCountBeforeForEffect(ev))
					ctx := effects.NewContext(g, item)
					ref, ok := ctx.SourceRef()
					if !ok || n <= 0 {
						return nil
					}
					for _, id := range g.TokensCreatedWithForEffect(game.PermissionCardRef(ref)) {
						if c, ok := g.LookupCardForEffect(id); ok && c.Name == "Kirri" {
							return g.AddCounterForEffect(id, ev.Label, n)
						}
					}
					return nil
				})),
			effects.Targeting(effects.Landfall("Yuma, Plant Parent — landfall: put a +1/+1 counter on target creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return g.AddCounterForEffect(id, game.CounterPlusOne, 1)
				}), effects.TargetCreature("target creature")),
		},
	})
}
