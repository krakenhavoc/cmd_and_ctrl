package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Greatbow Doyen — Creature — Elf Archer {4}{G}, 2/4 (Morningtide, #5592):
//
//	"Other Archer creatures you control get +1/+1.
//	 Whenever an Archer you control deals damage to a creature, that Archer
//	 deals that much damage to that creature's controller."
//
// Mad Auntie's tribal lord over Archers (layer 7c), and Flesh Reaver's damage
// watch for any Archer of yours: one trigger per damage event, carrying the
// damage actually dealt and the creature's controller as it was when the damage
// was dealt (the event comes before the state-based actions that may kill it).
// The Archer deals the damage as the object it was, so one that has left still
// does (CR 608.2h). Damage to a player or a planeswalker does not trigger it.
//
// No simplification.
func init() {
	const label = "Greatbow Doyen — that Archer deals that much damage to that creature's controller"
	effects.Register(effects.Spec{
		OracleID:     "b32c3a35-cc77-43fa-96e1-5ec8c0ab056f",
		Name:         "Greatbow Doyen",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Archer"}, Others: true, YoursOnly: true}, 1, 1),
		},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || ev.Amount <= 0 {
					return false
				}
				dealer, ok := g.LookupCardForEffect(ev.Source)
				if !ok || dealer.Controller != source.Controller || !dealer.HasSubtype(source.TextSubtype("Archer")) {
					return false
				}
				victim, ok := g.LookupCardForEffect(ev.Target)
				return ok && effects.OnBattlefield(g, ev.Target) && victim.IsCreature()
			},
			Key: label,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, label)
				item.Params.Amount = ev.Amount
				if dealer, ok := g.LookupCardForEffect(ev.Source); ok {
					item.Params.Object = game.ObjectRef{ID: dealer.InstanceID, Epoch: dealer.ObjectEpoch}
				}
				if victim, ok := g.LookupCardForEffect(ev.Target); ok {
					item.Params.Player = victim.Controller
				}
				return item
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Params.Player == uuid.Nil || item.Params.Amount <= 0 {
					return nil
				}
				obj := item.Params.Object
				return effects.DealDamage{Source: obj.ID, SourceObject: &obj, Target: item.Params.Player, Amount: item.Params.Amount}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
