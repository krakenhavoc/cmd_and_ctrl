package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Druid's Call — Enchantment — Aura {1}{G} (Odyssey, S82 gap batch d013, #5613):
//
//	"Enchant creature
//	 Whenever enchanted creature is dealt damage, its controller creates that
//	 many 1/1 green Squirrel creature tokens."
//
// Barbed Servitor's damage trigger (it waits for the damage dealt together to
// finish, so "that many" is the total, CR 120.3, CR 510.2) on an Aura. The
// enchanted creature's controller is read as the trigger resolves, from the
// creature's last-known information if it died to the damage, so they still
// get the Squirrels.
//
// No simplification.
func init() {
	const label = "Druid's Call — its controller creates that many 1/1 green Squirrel creature tokens"
	effects.Register(effects.Spec{
		OracleID:     "e71f4fe8-2ecd-450b-8c41-5e38d749f59d",
		Name:         "Druid's Call",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventDealDamage && ev.Amount > 0 &&
					source.AttachedTo.Kind == game.TargetCard && source.AttachedTo.ID == ev.Target
			},
			Key:        label,
			AtBatchEnd: effects.ThatMuchDamage(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
					return nil
				}
				var who uuid.UUID
				if c, ok := g.LookupCardForEffect(item.Trigger.Event.Target); ok {
					who = c.Controller
				} else if info, ok := g.LastKnownPermanentForEffect(item.Trigger.Event.Target); ok {
					who = info.Controller
				}
				if who == uuid.Nil || g.PlayerByIDForEffect(who) == nil {
					return nil
				}
				return effects.CreateToken{Controller: who, Template: effects.TokenCard("1/1 green Squirrel"), N: item.Trigger.Event.Amount}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
