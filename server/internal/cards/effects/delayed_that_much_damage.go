package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// delayed_that_much_damage.go: "whenever <that creature> deals damage this
// turn, ... that much" (Spiritualize, Paladin of Prahv's forecast, Vigorous
// Charge) and "whenever that creature is dealt damage this turn, ... that much"
// (Arcbond) as delayed triggered abilities. All the damage dealt at one time is
// one event (CR 510.2, 603.2c), so a trampler that hits a blocker and a player
// triggers once and "that much" is the total. This is ThatMuchDamageDealtAtLeast
// and ThatMuchDamage (batch_total.go) for a trigger with no permanent behind it.
//
// Each condition names the creature, so OncePerBatch fires the trigger for the
// first damage event of the damage instance, and the body adds up the rest from
// the event log as it resolves. The creature is the object in the condition's
// parameters (CR 603.7c, 400.7).

// theNamedObjectsDamage is the conditions' shared test: `id` is the object the
// trigger names, live or as it last existed.
func theNamedObjectsDamage(ev game.Event, g *game.Game, p game.EffectParams, id uuid.UUID) []uuid.UUID {
	if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || id == uuid.Nil || id != p.Object.ID {
		return nil
	}
	if ref, ok := g.PermanentRefForEffect(id); !ok || ref != p.Object {
		return nil
	}
	return []uuid.UUID{id}
}

// On-disk keys: never renamed, never reused.
var (
	theNamedCreatureDealsDamageCondition = game.DelayedEachCondition("damage/the-named-creature-deals-damage-at-one-time",
		func(ev game.Event, _ *game.DelayedTrigger, g *game.Game, p game.EffectParams) []uuid.UUID {
			return theNamedObjectsDamage(ev, g, p, ev.Source)
		})

	theNamedCreatureDealsCombatDamageCondition = game.DelayedEachCondition("damage/the-named-creature-deals-combat-damage-at-one-time",
		func(ev game.Event, _ *game.DelayedTrigger, g *game.Game, p game.EffectParams) []uuid.UUID {
			if !ev.Combat {
				return nil
			}
			return theNamedObjectsDamage(ev, g, p, ev.Source)
		})

	theNamedCreatureIsDealtDamageCondition = game.DelayedEachCondition("damage/the-named-creature-is-dealt-damage-at-one-time",
		func(ev game.Event, _ *game.DelayedTrigger, g *game.Game, p game.EffectParams) []uuid.UUID {
			return theNamedObjectsDamage(ev, g, p, ev.Target)
		})

	gainThatMuchDamageDealtBody = game.SimpleDelayedBody("damage/gain-that-much-dealt-at-one-time", func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil {
			return nil
		}
		n := damageAtOneTime(g, item.Trigger.Event, func(a, b game.Event) bool { return a.Source == b.Source })
		return GainLife{Player: item.Controller, Amount: n}.Apply(NewContext(g, item))
	})
)

// damageAtOneTime is the total of the damage dealt at the same time as `first`,
// the event that fired the trigger, over the events `same` accepts with it. The
// damage instance is what tells two damage instructions of one resolution apart.
// It is not saved, so for noncombat damage restored from a snapshot only the
// firing event's own amount is known to belong; a combat damage step is a batch
// of its own.
func damageAtOneTime(g *game.Game, first game.Event, same func(a, b game.Event) bool) int {
	if first.DamageInstance == 0 && !first.Combat {
		return max(first.Amount, 0)
	}
	total := 0
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := g.Events[i]
		if ev.Seq < first.Seq {
			break
		}
		if ev.Kind == game.EventDealDamage && ev.Amount > 0 && ev.Batch == first.Batch &&
			ev.DamageInstance == first.DamageInstance && ev.Combat == first.Combat && same(ev, first) {
			total += ev.Amount
		}
	}
	return max(total, first.Amount)
}

// GainThatMuchWheneverItDealsDamageThisTurn sets up "whenever <creature> deals
// damage this turn, you gain that much life", or "combat damage" when
// combatOnly, for the permanent `id` is as this resolves.
func GainThatMuchWheneverItDealsDamageThisTurn(ctx *Context, id uuid.UUID, combatOnly bool, label string) error {
	ref, ok := ctx.Game.PermanentRefForEffect(id)
	if !ok {
		return nil
	}
	cond := theNamedCreatureDealsDamageCondition
	if combatOnly {
		cond = theNamedCreatureDealsCombatDamageCondition
	}
	return DelayedOnEvent{
		Label:        label,
		On:           []game.EventKind{game.EventDealDamage},
		Condition:    cond,
		CondParams:   game.EffectParams{Object: ref},
		Body:         gainThatMuchDamageDealtBody,
		Repeats:      true,
		OncePerBatch: true,
	}.Apply(ctx)
}
