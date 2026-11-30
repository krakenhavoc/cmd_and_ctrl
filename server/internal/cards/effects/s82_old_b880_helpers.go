package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldB880WallDealtDamageByAttacker is Glyph of Life's delayed condition:
// damage was dealt to one of the creatures the trigger captured (the Wall
// the spell targeted) by a creature that is attacking.
var OldB880WallDealtDamageByAttacker = game.DelayedCondition("old-b880/wall-dealt-damage-by-an-attacking-creature",
	func(ev game.Event, dt *game.DelayedTrigger, g *game.Game, _ game.EffectParams) bool {
		if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || dt == nil {
			return false
		}
		hit := false
		for _, id := range dt.Cards {
			if id == ev.Target {
				hit = true
			}
		}
		if !hit {
			return false
		}
		src, ok := g.LookupCardForEffect(ev.Source)
		return ok && src.IsCreature() && src.AttackingTarget != uuid.Nil
	})

// OldB880GainThatMuchLife is "you gain that much life": the amount of the
// damage event that fired the delayed trigger.
var OldB880GainThatMuchLife = game.SimpleDelayedBody("old-b880/gain-life-equal-to-the-damage-dealt",
	func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
			return nil
		}
		return GainLife{Amount: item.Trigger.Event.Amount}.Apply(NewContext(g, item))
	})

// OldB880ExchangeLifeWithTargetPlayer swaps the activator's life total with the
// first legal player target's (Magus of the Mirror, Mirror Universe). The
// controller is read off the item rather than off the source, which may be in
// the graveyard by now, sacrificed as part of the cost.
func OldB880ExchangeLifeWithTargetPlayer(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	victim, ok := FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	return ExchangeLifeTotals(ctx, item.Controller, victim)
}
