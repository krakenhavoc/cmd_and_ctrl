package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Essence Sliver — Creature — Sliver {3}{W}, 3/3 (Secret Lair Drop):
//
//	"Whenever a Sliver deals damage, its controller gains that much life."
//
// One trigger for all the damage any one Sliver at the table deals at one time,
// combat or not, to anything, whoever controls it. The damage event carries the Sliver's controller
// as its actor (Brood Sliver), so the life goes to that player even when the
// Sliver has died to the same damage, and the amount is the damage actually dealt
// (prevented damage gains nothing). The "Sliver" word is read through this card's
// own text (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1f35f5e3-ddd1-4293-96f8-1181bbda77eb",
		Name:         "Essence Sliver",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WithAtBatchEnd(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || ev.Amount <= 0 {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.Source)
				return ok && effects.OfCreatureType("Sliver")(g, source.Controller, game.ThroughTextOf(source, c))
			}, "Essence Sliver — its controller gains that much life",
				func(g *game.Game, item *game.StackItem) error {
					ev := item.Trigger.Event
					who := ev.Actor
					if who == uuid.Nil {
						if c, ok := g.LookupCardForEffect(ev.Source); ok {
							who = c.Controller
						}
					}
					if g.PlayerByIDForEffect(who) == nil || ev.Amount <= 0 {
						return nil
					}
					return effects.GainLife{Player: who, Amount: ev.Amount}.Apply(effects.NewContext(g, item))
				}), effects.ThatMuchDamageDealtAtLeast(1)),
		},
	})
}
