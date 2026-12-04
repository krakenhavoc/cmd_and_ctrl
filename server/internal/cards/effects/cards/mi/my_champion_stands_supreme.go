package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Champion Stands Supreme — Ongoing Scheme (Duskmourn Commander, GAP7
// batch f215, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Your commander has ward {2}.
//	 Whenever your commander attacks, put two +1/+1 counters on it.
//	 When your commander leaves the battlefield, abandon this scheme."
//
// "Your commander" is a permanent the archenemy owns with the commander
// designation (CR 903.3), whoever controls it. The ward is a granted ward
// (Bronze Guardian's WardGranted, CR 702.21a) read from the face-up scheme:
// a spell or ability an opponent of the commander's controller targets it
// with is countered unless its controller pays {2}. The attack trigger puts
// the counters on the commander if it is still on the battlefield as the
// ability resolves. Any commander of theirs leaving the battlefield, to any
// zone, abandons the scheme (CR 701.33).
//
// No simplification.
func init() {
	const name = "My Champion Stands Supreme"
	effects.Register(effects.Spec{
		OracleID:     "79df732b-9414-4a8e-b63d-4cbae8c038bd",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WardGranted(effects.WardMana("{2}"), name+" — your commander has ward {2}",
				func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return effects.F215IsYourCommander(target, source.Controller)
				}),
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && effects.F215IsYourCommander(&c, source.Controller)
			}, name+" — your commander attacked; put two +1/+1 counters on it",
				func(g *game.Game, item *game.StackItem) error {
					id := item.Trigger.Event.CardID
					if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
						return nil
					}
					return effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 2}.Apply(effects.NewContext(g, item))
				}),
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && effects.F215IsYourCommander(&c, source.Controller)
			}, name+" — your commander left the battlefield; abandon this scheme",
				func(g *game.Game, item *game.StackItem) error {
					effects.AbandonThisScheme(g, item)
					return nil
				}),
		},
	})
}
