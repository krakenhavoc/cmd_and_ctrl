package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ThisDealtCombatDamageToAnOpponent is "whenever this creature deals combat
// damage to an opponent" (Mindscour Dragon): positive combat damage from the
// source to a player who is not the source's controller. Damage to a
// planeswalker or a battle is not damage to an opponent.
func ThisDealtCombatDamageToAnOpponent(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
	return ThisDealtCombatDamageToAPlayer(ev, source, c, g) && g.IsOpponent(source.Controller, ev.Target)
}

// Arcbond's delayed trigger is "Whenever that creature is dealt damage this turn,
// it deals that much damage to each other creature and each player"
// (CR 603.7b, 120.3): the damaged creature is the damage source and the amount is
// the damage it was just dealt, the total when several sources deal it at one
// time (CR 510.2, 603.2c).

// The condition and body before the trigger counted all of that damage, kept for
// a delayed trigger restored from an older save.
var _ = game.DelayedCondition("damage/the-chosen-creature-is-dealt-damage",
	func(ev game.Event, _ *game.DelayedTrigger, g *game.Game, p game.EffectParams) bool {
		if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || len(p.Objects) == 0 || ev.Target != p.Objects[0].ID {
			return false
		}
		_, ok := g.PermanentForEffect(p.Objects[0])
		return ok
	})

var _ = game.SimpleDelayedBody("arcbond/reflect-the-damage", func(g *game.Game, item *game.StackItem) error {
	return arcbondReflect(g, item, NewContext(g, item).Trigger().Event.Amount)
})

var arcbondTotalBody = game.SimpleDelayedBody("arcbond/reflect-the-damage-dealt-at-one-time", func(g *game.Game, item *game.StackItem) error {
	n := damageAtOneTime(g, NewContext(g, item).Trigger().Event, func(a, b game.Event) bool { return a.Target == b.Target })
	return arcbondReflect(g, item, n)
})

// arcbondReflect is "it deals that much damage to each other creature and each
// player", `it` being the creature that was dealt the damage.
func arcbondReflect(g *game.Game, item *game.StackItem, amount int) error {
	ctx := NewContext(g, item)
	creature := ctx.Trigger().Event.Target
	if _, ok := g.PermanentRefForEffect(creature); !ok || amount <= 0 {
		return nil
	}
	var victims []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() && c.InstanceID != creature {
			victims = append(victims, c.InstanceID)
		}
	}
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated {
			victims = append(victims, p.ID)
		}
	}
	return g.DamageInstanceForEffect(func() error {
		for _, v := range victims {
			if err := (DealDamage{Source: creature, Target: v, Amount: amount}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// ArcbondChooseTarget schedules Arcbond's repeating delayed trigger about the
// target creature as the spell resolves (CR 603.7c: it follows that object).
func ArcbondChooseTarget(ctx *Context, id uuid.UUID) error {
	ref, ok := ctx.Game.PermanentRefForEffect(id)
	if !ok {
		return nil
	}
	ctx.Game.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   ctx.Controller(),
		SourceCardID: ctx.Source(),
		Label:        "Arcbond — the chosen creature deals that much damage to each other creature and each player",
		On:           []game.EventKind{game.EventDealDamage},
		Condition:    theNamedCreatureIsDealtDamageCondition,
		CondParams:   game.EffectParams{Object: ref},
		Body:         arcbondTotalBody,
		Repeats:      true,
		OncePerBatch: true,
	})
	return nil
}
