package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Greven il-Vec — Vanguard (Vanguard series, hand -1, life +2):
//
//	"Whenever a creature you control deals damage to a creature, destroy the
//	 other creature. It can't be regenerated."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232), for each time a creature its owner controls deals damage, combat
// or not, to a creature on the battlefield. The damaged creature is named as
// the object it was as the trigger goes on the stack, and is destroyed as it
// resolves only while it is still that object (CR 400.7, 603.10a); the
// destruction ignores regeneration (CR 701.19c). Not targeted. No
// simplification.
func init() {
	const label = "Greven il-Vec — destroy the damaged creature; it can't be regenerated"
	effects.Register(effects.Spec{
		OracleID:     "e4d9c50e-d248-43df-bdc3-665cbe5085ea",
		Name:         "Greven il-Vec",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || ev.Amount <= 0 {
					return false
				}
				dealer, ok := g.LookupCardForEffect(ev.Source)
				if !ok || !dealer.IsCreature() || dealer.Controller != source.Controller {
					return false
				}
				_, ok = effects.B28CreatureWasDealtDamage(ev, g)
				return ok
			},
			Key: label,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, label)
				item.Params.Object = effects.DamagedCreatureRef(g, ev.Target)
				return item
			},
			Effect: effects.OldC003DestroyDamagedCreatureNoRegeneration,
		}},
	})
}
