package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Roaring Toeclaws — Legendary Creature — Dinosaur {3}{G}{G}, 5/5 (Unknown
// Event, S82 gap7 f077, #6479):
//
//	"Whenever The Roaring Toeclaws or another creature you control with mana
//	 value five or greater becomes untapped, put +1/+1 counters on it equal to
//	 its power."
//
// Aerie Worshippers' untap event (EventUntapCard) on a creature the controller
// controls with mana value five or greater, the Toeclaws itself included. The
// number is the creature's power as the trigger resolves (CR 608.2b), counters
// and pumps included, and the counters go on that creature if it is still on the
// battlefield; a creature that has gone gets nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4adff50b-4e7f-430d-a0b3-068e1387ae27",
		Name:         "The Roaring Toeclaws",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventUntapCard, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				if !ok || !c.IsCreature() || c.Controller != source.Controller {
					return false
				}
				mv, ok := g.ManaValueForEffect(c)
				return ok && mv >= 5
			}, "The Roaring Toeclaws — put +1/+1 counters on it equal to its power",
				func(g *game.Game, item *game.StackItem) error {
					id := item.Trigger.Event.CardID
					if !effects.OnBattlefield(g, id) {
						return nil
					}
					c, ok := g.LookupCardForEffect(id)
					if !ok {
						return nil
					}
					return effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: c.CurrentPower()}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
