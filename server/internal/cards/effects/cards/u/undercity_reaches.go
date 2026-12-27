package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Undercity Reaches — Plane — Ravnica (Planechase Anthology, S82 gap7, #6479):
//
//	"Whenever a creature deals combat damage to a player, its controller may
//	 draw a card.
//	 Whenever chaos ensues, you have no maximum hand size for the rest of the
//	 game."
//
// A plane (ADR 0216 §6). The draw belongs to the damaging creature's
// controller, not to the planar controller: the trigger is Edric's shape, the
// controller read off the event's Actor, stamped when the damage was dealt, so
// a creature that died to the same combat damage still lets its controller
// draw (CR 603.10, CR 608.2h). That player is the one asked. The chaos ability
// (CR 311.7) sets the planar controller's maximum hand size to none for good
// (CR 402.2, CR 514.1).
//
// No simplification.
func init() {
	const drawKey = "Undercity Reaches — the creature's controller may draw a card"
	effects.Register(effects.Spec{
		OracleID:     "f3f5a033-d063-4250-9cfe-4c3c1a2725f1",
		Name:         "Undercity Reaches",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.MayDraw(game.TriggeredAbility{
				Watches:     []game.EventKind{game.EventDealDamage},
				DamageWatch: game.DamageWatch{CombatOnly: true},
				Key:         drawKey,
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
					if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 || g.PlayerByIDForEffect(ev.Target) == nil {
						return false
					}
					src, ok := g.LookupCardForEffect(ev.Source)
					return ok && src.IsCreature()
				},
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
					if ev.Actor == uuid.Nil {
						return nil
					}
					return game.NewTriggeredItem(source, drawKey)
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.DrawCards{Player: item.Trigger.Event.Actor, N: 1}.Apply(effects.NewContext(g, item))
				},
				OptionalPrompt: &game.TriggerOptionalPrompt{
					Question: "Undercity Reaches — draw a card?",
					Chooser: func(ev game.Event, _ *game.Card, _ *game.Game) uuid.UUID {
						return ev.Actor
					},
				},
			}, 1),
			effects.WheneverChaosEnsues("Undercity Reaches — you have no maximum hand size for the rest of the game",
				func(g *game.Game, item *game.StackItem) error {
					return g.SetMaxHandSizeForEffect(item.Controller, game.NoMaxHandSize)
				}),
		},
	})
}
