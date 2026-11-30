package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b870_helpers.go — shared pieces of S82 OLD batch 870 (Legends
// Auras, #5639): Dream Coat, Cocoon, Infinite Authority, Spirit Shackle,
// Backfire and Spectral Cloak.

// oldB870DreamCoatColors is Dream Coat's second half: the enchanted creature
// the tail carries becomes exactly the chosen colors with no duration (CR
// 611.2a, 613.1e), if it is still on the battlefield. An on-disk key.
var oldB870DreamCoatColors = CardTail("then/s82-old-b870-dream-coat-becomes-colors", func(ctx *Context, o game.TailOutcome) error {
	colors := game.ColorSetLetters(o.Tail.Word)
	if len(colors) == 0 || len(o.Tail.Carry) == 0 || !OnBattlefield(ctx.Game, o.Tail.Carry[0]) {
		return nil
	}
	return ScopedEffectFor{
		Target:   o.Tail.Carry[0],
		Mods:     []game.Mod{game.SetColorsMod(colors...)},
		Duration: game.IndefiniteDuration(),
		Label:    "Dream Coat — becomes " + game.ColorSetName(o.Tail.Word),
	}.Apply(ctx)
})

// OldB870DreamCoat is "Enchanted creature becomes the color or colors of your
// choice": the Aura's controller names the colors as the ability resolves, for
// the creature the Aura enchants then (CR 608.2h). An Aura attached to nothing
// asks nothing.
func OldB870DreamCoat(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	host, ok := EnchantedCreatureAsItResolves(ctx)
	if !ok || !OnBattlefield(g, host) {
		return nil
	}
	then := ctx.ItemTail(oldB870DreamCoatColors)
	then.Carry = []uuid.UUID{host}
	ChooseColorsTail(game.ColorForBenefit, g, item.Controller, item.SourceCardID,
		"Dream Coat — choose the color or colors the enchanted creature becomes", then)
	return nil
}

// OldB870TapEnchantedAndPutPupaCounters is Cocoon's enters trigger: "tap
// enchanted creature and put three pupa counters on this Aura".
func OldB870TapEnchantedAndPutPupaCounters(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if err := TapAttachedHost(g, item); err != nil {
		return err
	}
	if !OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	return AddCounter{Target: item.SourceCardID, Kind: "pupa", N: 3}.Apply(ctx)
}

// OldB870PupaHoldsItDown is "Enchanted creature doesn't untap during your untap
// step if this Aura has a pupa counter on it." "Your" is the Aura's controller,
// and a permanent untaps only in its own controller's untap step (CR 502.3), so
// the bar holds while the creature is under the Aura's controller.
func OldB870PupaHoldsItDown() game.UntapStepRestriction {
	return game.UntapStepRestriction{
		Label: "enchanted creature doesn't untap during your untap step while this Aura has a pupa counter",
		Restricts: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return AttachedToSource(target, g, source) && source.Counters["pupa"] > 0 &&
				target.Controller == source.Controller
		},
	}
}

// OldB870CocoonUpkeep is Cocoon's upkeep trigger: "remove a pupa counter from
// this Aura. If you can't, sacrifice it, put a +1/+1 counter on enchanted
// creature, and that creature gains flying." With the Aura on the battlefield it
// loses one counter while it has one; with none to remove it is sacrificed and
// the creature it enchanted grows and keeps flying for good.
func OldB870CocoonUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	aura, ok := ctx.SourcePermanent()
	if !ok || aura.Left || !OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	if aura.Counters["pupa"] > 0 {
		return AddCounter{Target: item.SourceCardID, Kind: "pupa", N: -1}.Apply(ctx)
	}
	if aura.AttachedTo.Kind != game.TargetCard {
		return SacrificePermanent{Target: item.SourceCardID}.Apply(ctx)
	}
	// The counter and flying do not depend on the sacrifice (they are the next
	// things the clause does), so the tail acts on whatever it is told.
	then := ctx.ItemTail(oldB870CocoonHatches)
	then.Carry = []uuid.UUID{aura.AttachedTo.ID}
	return SacrificePermanent{Target: item.SourceCardID, ThenTail: then}.Apply(ctx)
}

// oldB870CocoonHatches is the rest of Cocoon's upkeep clause once the Aura has
// been sacrificed: the creature it enchanted gets a +1/+1 counter and gains
// flying with no duration, if it is still on the battlefield. An on-disk key.
var oldB870CocoonHatches = CardTail("then/s82-old-b870-cocoon-hatches", func(ctx *Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 || !OnBattlefield(ctx.Game, o.Tail.Carry[0]) {
		return nil
	}
	host := o.Tail.Carry[0]
	if err := (AddCounter{Target: host, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
		return err
	}
	return ScopedEffectFor{
		Target:   host,
		Mods:     []game.Mod{game.AddKeywordsMod("flying")},
		Duration: game.IndefiniteDuration(),
		Label:    "Cocoon — gains flying",
	}.Apply(ctx)
})

// OldB870UntappedHost is "as long as it's untapped" for Spectral Cloak.
func OldB870UntappedHost(host *game.Card, _ *game.Game, _ *game.Card) bool { return !host.Tapped }

// OldB870SpiritShackleCounter is "put a -0/-2 counter on it": the creature that
// became tapped, if it is still on the battlefield.
func OldB870SpiritShackleCounter(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || !OnBattlefield(g, item.Trigger.Event.CardID) {
		return nil
	}
	return AddCounter{Target: item.Trigger.Event.CardID, Kind: "-0/-2", N: 1}.Apply(NewContext(g, item))
}

// OldB870Backfire is "Whenever enchanted creature deals damage to you, this
// Aura deals that much damage to that creature's controller." "You" is the
// Aura's controller. The amount and the creature's controller are recorded as
// the trigger goes on the stack, so a creature that dies afterwards still costs
// its controller.
func OldB870Backfire(label string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventDealDamage},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.Kind == game.EventDealDamage && ev.Amount > 0 && ev.Target == source.Controller &&
				source.IsAttachedTo(ev.Source)
		},
		Key: label,
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Amount = ev.Amount
			if c, ok := g.LookupCardForEffect(ev.Source); ok {
				item.Params.Player = c.Controller
			}
			return item
		},
		Effect: S82OldB811DealRecordedDamageToRecordedPlayer,
	}
}

// OldB870InfiniteAuthorityPair is Infinite Authority's condition: the enchanted
// creature blocks, or becomes blocked by, a creature with toughness 3 or less (one
// event for each blocker-attacker pair, CR 509.3b, 509.3d).
func OldB870InfiniteAuthorityPair(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	host := g.AttachedHostOf(source)
	if host == nil {
		return false
	}
	foe := SkewerSlingerFoe(ev, host.InstanceID)
	if foe == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(foe)
	if !ok || !c.IsCreature() {
		return false
	}
	return c.Effective().Toughness <= 3
}

// OldB870InfiniteAuthorityBuild records the other creature and the first one as
// the objects they are now (CR 400.7).
func OldB870InfiniteAuthorityBuild(label string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		host := g.AttachedHostOf(source)
		if host == nil {
			return item
		}
		foe := SkewerSlingerFoe(ev, host.InstanceID)
		item.Params.Objects = []game.ObjectRef{DamagedCreatureRef(g, foe), DamagedCreatureRef(g, host.InstanceID)}
		return item
	}
}

// OldB870InfiniteAuthoritySchedule is the trigger's resolution: at the
// beginning of the end of combat step the other creature is destroyed, and
// if that happened the next end step puts a +1/+1 counter on the first creature.
func OldB870InfiniteAuthoritySchedule(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		objs := item.Params.Objects
		if len(objs) != 2 || objs[0].ID == uuid.Nil {
			return nil
		}
		return ScheduleDelayedTrigger{
			At:     game.StepEndCombat,
			Label:  label,
			Cards:  []uuid.UUID{objs[0].ID},
			Body:   oldB870InfiniteAuthorityDestroy,
			Params: game.EffectParams{Objects: objs},
		}.Apply(NewContext(g, item))
	}
}

// oldB870InfiniteAuthorityDestroy destroys the other creature if it is still
// the object it was; what it destroyed is told to a continuation, which
// schedules the +1/+1 counter for the next end step only for a creature that
// was destroyed this way (a regenerated or indestructible one was not).
var oldB870InfiniteAuthorityDestroy = game.DelayedBody("s82-old-b870/infinite-authority-destroy",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		if len(p.Objects) != 2 {
			return nil
		}
		foe, first := p.Objects[0], p.Objects[1]
		c, ok := g.LookupCardForEffect(foe.ID)
		if !ok || c.ObjectEpoch != foe.Epoch || !OnBattlefield(g, foe.ID) {
			return nil
		}
		then := NewContext(g, item).ItemTail(oldB870InfiniteAuthorityDestroyed)
		then.Carry = []uuid.UUID{first.ID}
		then.N = first.Epoch
		return g.DestroyPermanentsKeyedForEffect([]uuid.UUID{foe.ID}, then)
	})

// oldB870InfiniteAuthorityDestroyed is the continuation of that destruction: if
// the creature was destroyed, the next end step puts a +1/+1 counter on the
// first creature. An on-disk key.
var oldB870InfiniteAuthorityDestroyed = CardTail("then/s82-old-b870-infinite-authority-destroyed", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	first := game.ObjectRef{ID: o.Tail.Carry[0], Epoch: o.Tail.N}
	return ScheduleDelayedTrigger{
		Label:  "Infinite Authority — put a +1/+1 counter on the first creature",
		Cards:  []uuid.UUID{first.ID},
		Body:   oldB870InfiniteAuthorityCounter,
		Params: game.EffectParams{Object: first},
	}.Apply(ctx)
})

// oldB870InfiniteAuthorityCounter puts the +1/+1 counter on the first creature
// if it is still the object it was on the battlefield.
var oldB870InfiniteAuthorityCounter = game.DelayedBody("s82-old-b870/infinite-authority-counter",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		c, ok := g.LookupCardForEffect(p.Object.ID)
		if !ok || c.ObjectEpoch != p.Object.Epoch || !OnBattlefield(g, p.Object.ID) {
			return nil
		}
		return AddCounter{Target: p.Object.ID, Kind: game.CounterPlusOne, N: 1}.Apply(NewContext(g, item))
	})
