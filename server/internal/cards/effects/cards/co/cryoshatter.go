package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cryoshatter — Enchantment — Aura {U} (Edge of Eternities, #4461):
//
//	"Enchant creature
//	 Enchanted creature gets -5/-0.
//	 When enchanted creature becomes tapped or is dealt damage, destroy it."
//
// The -5/-0 is a layer 7c change on the host (pumpEnchantedCreature). The
// trigger is one printed ability on three events: a tap (the tap event, and
// the attack that taps it, EnchantedPermanentBecameTapped) and damage dealt
// to the host by any source. Simultaneous damage from several sources is
// one batch and one trigger. "It" is the creature the event names, so the
// destroy still lands if the Aura has left by then; a creature that is
// already gone is not destroyed again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "865715e9-6759-4e01-803d-702c959e386e",
		Name:         "Cryoshatter",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static:       []game.StaticAbility{effects.PumpEnchantedCreature(-5, 0)},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.AboutEventTarget(effects.OnAny([]game.EventKind{game.EventTapCard, game.EventAttack, game.EventDealDamage},
				func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
					if ev.Kind == game.EventDealDamage {
						return ev.Amount > 0 && source.AttachedTo.Kind == game.TargetCard && source.AttachedTo.ID == ev.Target
					}
					return effects.EnchantedPermanentBecameTapped(ev, source, ch, g)
				},
				"Cryoshatter — destroy enchanted creature",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					id := item.Trigger.Event.CardID
					here := ctx.TriggerSubjectHere(id)
					if item.Trigger.Event.Kind == game.EventDealDamage {
						id, here = ctx.EventTargetHere()
					}
					if !here {
						return nil
					}
					return effects.DestroyTarget{Target: id}.Apply(ctx)
				}))),
		},
	})
}
