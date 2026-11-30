package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b897_helpers.go — shared shapes of Limited Edition Alpha batch 897
// (S82 OLD, #5642): Auras.

// PowerLeakPayment is Power Leak's upkeep (Errant Minion's shape, at an
// enchantment's controller): that player may pay any amount of mana; the Aura
// deals 2 damage to them and X of it is prevented.
func PowerLeakPayment(g *game.Game, item *game.StackItem) error {
	if item == nil || item.Trigger == nil {
		return nil
	}
	return MayPayX{
		Chooser: item.Trigger.Event.Actor,
		Symbol:  "{1}",
		Label:   "Power Leak",
		Buys:    "prevent X of the 2 damage this Aura deals to you",
		Goal:    func(_ *Context, ceiling int) int { return min(ceiling, 2) },
		Unit:    game.PayAmountDamage,
		Then:    powerLeakDamage,
		Carry:   []uuid.UUID{item.Trigger.Event.Actor},
	}.Apply(NewContext(g, item))
}

// powerLeakDamage is Errant Minion's damage-minus-prevented step: the same
// Aura rider ("deals 2 damage to that player, prevent X of it"), so it
// shares errantMinionHit.
var powerLeakDamage = PayUnlessBranches("pay-unless/old-b897-power-leak-damage",
	func(ctx *Context, r game.PayUnlessAnswer) error { return errantMinionHit(ctx, r, r.Number) },
	func(ctx *Context, r game.PayUnlessAnswer) error { return errantMinionHit(ctx, r, 0) })

// EnchantedPermanentsControllerTakesDamage is "this Aura deals N damage to
// that player", said of the controller of the permanent the Aura enchants
// as the trigger resolves (Psychic Venom, Warp Artifact).
func EnchantedPermanentsControllerTakesDamage(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if item == nil || item.Trigger == nil {
			return nil
		}
		who := item.Trigger.Event.Actor
		if item.Trigger.Event.Kind == game.EventTapCard || item.Trigger.Event.Kind == game.EventAttack {
			c, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
			if !ok {
				return nil
			}
			who = c.Controller
		}
		if p := g.PlayerByIDForEffect(who); p == nil || p.Eliminated {
			return nil
		}
		return DealDamage{Source: item.SourceCardID, Target: who, Amount: n}.Apply(NewContext(g, item))
	}
}

// EnchantedCreatureHasFlying is Earthbind's intervening "if enchanted
// creature has flying", read through the layers.
func EnchantedCreatureHasFlying(g *game.Game, source *game.Card) bool {
	host := g.AttachedHostOf(source)
	return host != nil && game.HasKeyword(host, "flying")
}

// EarthbindHitsAFlier is Earthbind's enters trigger: if the enchanted
// creature has flying, the Aura deals 2 damage to it and the Aura gains
// "Enchanted creature loses flying" (written as a layer 6 loss on the host
// for as long as the Aura remains, which is as long as it enchants it).
func EarthbindHitsAFlier(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	aura, ok := ctx.SourcePermanent()
	if !ok || aura.AttachedTo.Kind != game.TargetCard {
		return nil
	}
	host := aura.AttachedTo.ID
	if err := (DealDamage{Source: item.SourceCardID, Target: host, Amount: 2}).Apply(ctx); err != nil {
		return err
	}
	dur, ok := DurationWhileSourceRemains(ctx, item.SourceCardID)
	if !ok {
		return nil
	}
	return ScopedEffectFor{
		Target:   host,
		Mods:     []game.Mod{game.RemoveKeywordsMod("flying")},
		Duration: dur,
		Label:    "Earthbind — enchanted creature loses flying",
	}.Apply(ctx)
}
