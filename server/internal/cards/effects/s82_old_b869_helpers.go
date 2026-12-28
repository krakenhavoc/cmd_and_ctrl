package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b869_helpers.go — shared pieces of S82 OLD batch 869 (Legends
// Auras, #5639): Blight, Demonic Torment, Takklemaggot, Puppet Master,
// Venarian Gold and Imprison.

// OldB869PreventCombatDamageDealtByAttached is "Prevent all combat damage that
// would be dealt by enchanted creature" (CR 615.1a): a prevention replacement
// matching combat damage whose source is the permanent the Aura is attached to.
func OldB869PreventCombatDamageDealtByAttached(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,
		PreventionNames: game.PreventionNamesSource, // CR 801.13b
		PreventsAll:     true,
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return src != nil && ev.Kind == game.RepEventDamage && ev.IsCombatDamage &&
				ev.DamageAmount > 0 && src.IsAttachedTo(ev.DamageSource)
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.Cancel()
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// OldB869MinusCounterOnEnchanted is "put a -0/-1 counter on that creature" for
// Takklemaggot's upkeep trigger: the creature the Aura enchants as the trigger
// resolves, or last enchanted once the Aura has left (CR 608.2h).
func OldB869MinusCounterOnEnchanted(g *game.Game, item *game.StackItem) error {
	host := LastAttachedHost(g, item)
	if host == nil {
		return nil
	}
	return AddCounter{Target: host.InstanceID, Kind: "-0/-1", N: 1}.Apply(NewContext(g, item))
}

// OldB869PuppetMasterReturn is Puppet Master's "When enchanted creature dies,
// return that card to its owner's hand. If that card is returned to its owner's
// hand this way, you may pay {U}{U}{U}. If you do, return this card to its
// owner's hand." The creature card is the one that died; it must still be in
// the graveyard to be returned, and only a card that really reached a hand
// offers the payment.
func OldB869PuppetMasterReturn(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := NewContext(g, item)
	dead := item.Trigger.Event.CardID
	if z := g.FindCardZoneForEffect(dead); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return ReturnToHandThen(g, []uuid.UUID{dead}, ctx.ItemTail(oldB869PuppetMasterReturned))
}

// oldB869PuppetMasterReturned is the payment, offered once the creature card
// has reached a hand. An on-disk key.
var oldB869PuppetMasterReturned = CardTail("s82-old-b869/puppet-master-returned", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return MayPay{
		Chooser:  ctx.Controller(),
		Cost:     "{U}{U}{U}",
		Question: "Puppet Master — pay {U}{U}{U} to return this card to its owner's hand?",
		Then:     OldB869PuppetMasterPaid,
	}.Apply(ctx)
})

// OldB869PuppetMasterPaid is the paid branch: the Aura, if it is still in the
// graveyard, returns to its owner's hand.
var OldB869PuppetMasterPaid = PayUnlessBranches("pay-unless/puppet-master-return-aura",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		aura := r.Source
		if z := ctx.Game.FindCardZoneForEffect(aura); z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		return ReturnFromGraveyard{Target: aura, Dest: game.ZoneHand}.Apply(ctx)
	}, nil)

// OldB869SleepCounters is Venarian Gold's enters trigger: "tap enchanted creature
// and put X sleep counters on it", X the value announced for the Aura spell
// (CR 107.3m). An Aura that came onto the battlefield some other way has X = 0.
func OldB869SleepCounters(label string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches:   []game.EventKind{game.EventETB},
		AppliesTo: Self,
		Key:       label,
		Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Amount = source.CastX()
			return item
		},
		Effect: func(g *game.Game, item *game.StackItem) error {
			host := LastAttachedHost(g, item)
			if host == nil {
				return nil
			}
			ctx := NewContext(g, item)
			if err := (TapTarget{Target: host.InstanceID}).Apply(ctx); err != nil {
				return err
			}
			if item.Params.Amount <= 0 {
				return nil
			}
			return AddCounter{Target: host.InstanceID, Kind: "sleep", N: item.Params.Amount}.Apply(ctx)
		},
	}
}

// OldB869SleepingDoesntUntap is "Enchanted creature doesn't untap during its
// controller's untap step if it has a sleep counter on it."
func OldB869SleepingDoesntUntap() game.UntapStepRestriction {
	return game.UntapStepRestriction{
		Label: "enchanted creature doesn't untap while it has a sleep counter",
		Restricts: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return AttachedToSource(target, g, source) && target.Counters["sleep"] > 0
		},
	}
}

// OldB869RemoveASleepCounter is "remove a sleep counter from that creature".
func OldB869RemoveASleepCounter(g *game.Game, item *game.StackItem) error {
	host := LastAttachedHost(g, item)
	if host == nil || host.Counters["sleep"] <= 0 {
		return nil
	}
	return AddCounter{Target: host.InstanceID, Kind: "sleep", N: -1}.Apply(NewContext(g, item))
}

// OldB869ImprisonActivation is Imprison's condition: a player activated an
// ability of the enchanted creature with {T} in its activation cost (a mana
// ability never reaches EventActivateAbility, CR 605.3b). A creature its own cost
// took off the battlefield is no longer enchanted (#7883).
func OldB869ImprisonActivation(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	return ev.Kind == game.EventActivateAbility && ev.TapCost && ev.StackItemID != uuid.Nil &&
		AnAbilityOfAttachedPermanentIsActivated(ev, source, lki, g)
}

// OldB869ImprisonAttacksOrBlocks is "whenever enchanted creature attacks or blocks":
// CardID is the creature on both EventAttack and EventBlock.
func OldB869ImprisonAttacksOrBlocks(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return (ev.Kind == game.EventAttack || ev.Kind == game.EventBlock) && source.IsAttachedTo(ev.CardID)
}

// OldB869ImprisonOffer asks the Aura's controller whether to pay {1}.
func OldB869ImprisonOffer(then game.PayUnlessElse, question string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil {
			return nil
		}
		ev := item.Trigger.Event
		return MayPay{
			Chooser:  item.Controller,
			Cost:     "{1}",
			Question: question,
			Then:     then,
			Carry:    []uuid.UUID{ev.StackItemID, ev.CardID},
		}.Apply(NewContext(g, item))
	}
}

func oldB869DestroyThisAura(ctx *Context, r game.PayUnlessAnswer) error {
	if !OnBattlefield(ctx.Game, r.Source) {
		return nil
	}
	return DestroyTarget{Target: r.Source}.Apply(ctx)
}

// OldB869ImprisonCounterOrDestroy is the first Imprison trigger's branches:
// paid, counter the ability that was activated; not paid, destroy the Aura.
var OldB869ImprisonCounterOrDestroy = PayUnlessBranches("pay-unless/imprison-counter-ability",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 || r.Carry[0] == uuid.Nil {
			return nil
		}
		return CounterTarget{StackID: r.Carry[0]}.Apply(ctx)
	}, oldB869DestroyThisAura)

// OldB869ImprisonRemoveOrDestroy is the second Imprison trigger's branches:
// paid, tap the creature, remove it from combat and unblock what only it
// blocked (CR 506.4, CR 509.1h); not paid, destroy the Aura. The creature is
// the one that attacked or blocked, and only while it is still that permanent.
var OldB869ImprisonRemoveOrDestroy = PayUnlessBranches("pay-unless/imprison-remove-from-combat",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) < 2 || !OnBattlefield(ctx.Game, r.Carry[1]) {
			return nil
		}
		creature := r.Carry[1]
		if err := (TapTarget{Target: creature}).Apply(ctx); err != nil {
			return err
		}
		ctx.Game.RemoveBlockerUnblockingForEffect(creature)
		return nil
	}, oldB869DestroyThisAura)
