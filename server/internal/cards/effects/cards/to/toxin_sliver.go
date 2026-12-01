package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Toxin Sliver — Creature — Sliver {3}{B}, 3/3 (Secret Lair Drop):
//
//	"Whenever a Sliver deals combat damage to a creature, destroy that creature. It
//	 can't be regenerated."
//
// Voracious Cobra's trigger over any Sliver at the table, its controller's or not: the
// damaged creature is named as the object it was when the damage was dealt (CR 510.2),
// so one that died to it, or left and came back, is not destroyed; the destruction
// ignores regeneration shields (CR 701.19c). One trigger per Sliver that dealt combat
// damage to a creature, from this card's controller's side of the stack. "Sliver" is a
// word of this card's text (CR 612.2).
//
// No simplification.
func init() {
	const label = "Toxin Sliver — destroy the creature the Sliver dealt combat damage to; it can't be regenerated"
	effects.Register(effects.Spec{
		OracleID:     "96ccad44-7912-4fdb-bb2d-9d16cc3cd68a",
		Name:         "Toxin Sliver",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 {
					return false
				}
				dealer, ok := g.LookupCardForEffect(ev.Source)
				if !ok || !dealer.IsCreature() || !dealer.HasSubtype(source.TextSubtype("Sliver")) {
					return false
				}
				target, ok := g.LookupCardForEffect(ev.Target)
				return ok && target.IsCreature() && effects.OnBattlefield(g, ev.Target)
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
