package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gift of Immortality — Enchantment — Aura {2}{W}:
//
//	"Enchant creature
//	 When enchanted creature dies, return that card to the battlefield
//	 under its owner's control. Return this card to the battlefield
//	 attached to that creature at the beginning of the next end step."
//
// Two instructions and a delay between them. The first is the Aura's
// dies trigger: the creature card comes back under its OWNER's control
// (not the Aura controller's), as a new object. The second is a
// delayed trigger (CR 603.7) scheduled as that returns, so the table
// can respond to it, and it names the creature by OBJECT: if the
// creature has left the battlefield again by the next end step — or
// come back as a different object — the Aura stays in the graveyard,
// because there is nothing for it to be attached to.
//
// The Aura returns under its owner's control and is attached by the
// same resolution that returns it (CR 303.4f: an Aura put onto the
// battlefield that way is attached to the object the effect names), so
// the CR 704.5m check never sees it unattached.
//
// A creature that cannot return (a token, a card already gone, a
// commander that went to the command zone) schedules nothing: the
// Aura has no creature to come back to.
//
// No simplification.
func init() {
	Register(Spec{
		OracleID:     "2c11c72f-5b04-47d8-bdf8-8d9d197ebc1b",
		Name:         "Gift of Immortality",
		Completeness: CompletenessFull,
		Targets:      EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			WhenEnchantedCreatureDies("Gift of Immortality — return that card to the battlefield", giftOfImmortalityReturnCreature),
		},
	})
}

// giftOfImmortalityReturnCreature is the dies trigger's effect: return
// the creature card under its owner's control and schedule the Aura's
// own return.
func giftOfImmortalityReturnCreature(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	dead, then := item.Trigger.Event.CardID, ctx.ItemTail(giftOfImmortalityReturned)
	if z := g.FindCardZoneForEffect(dead); z != nil && z.Kind == game.ZoneExile {
		return ReturnFromExile{Target: dead, ThenTail: then}.Apply(ctx)
	}
	return ReturnFromGraveyard{Target: dead, Dest: game.ZoneBattlefield, ThenTail: then}.Apply(ctx)
}

// giftOfImmortalityReturned schedules the Aura's return, once the creature is
// back. An on-disk key.
var giftOfImmortalityReturned = EnteredTail("gift-of-immortality/returned", func(ctx *Context, entered uuid.UUID, _ game.TailOutcome) error {
	c, ok := BattlefieldCardForEffect(ctx.Game, entered)
	if !ok {
		return nil
	}
	return ScheduleDelayedTrigger{
		Label:  "Gift of Immortality — return this card to the battlefield attached to that creature",
		Cards:  []uuid.UUID{ctx.Source()},
		Body:   GiftOfImmortalityReturnAuraBody,
		Params: game.EffectParams{Object: game.ObjectRef{ID: entered, Epoch: c.ObjectEpoch}},
	}.Apply(ctx)
})

// giftOfImmortalityReturnAura is the delayed trigger's body
// (giftOfImmortalityReturnAuraBody, delayed_bodies.go): return the
// Aura, which item.Targets names, and attach it to the creature p.Object
// names — while that is still the same object on the battlefield.
func giftOfImmortalityReturnAura(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	if len(item.Targets) == 0 {
		return nil
	}
	host, ok := g.LookupCardForEffect(p.Object.ID)
	if !ok || host.ObjectEpoch != p.Object.Epoch || !OnBattlefield(g, p.Object.ID) {
		return nil
	}
	aura := item.Targets[0].ID
	z := g.FindCardZoneForEffect(aura)
	if z == nil || (z.Kind != game.ZoneGraveyard && z.Kind != game.ZoneExile) {
		return nil
	}
	// It ENTERS attached to the creature (#3158): the effect names the
	// host, so CR 303.4f asks nothing, and the CR 704.5m check never
	// sees the Aura unattached.
	return g.PutOntoBattlefieldTogetherKeyedForEffect(
		[]game.BatchEntry{{CardID: aura, From: z.Kind}},
		game.ZoneEntryOptions{AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: p.Object.ID}},
		game.KeyedTail{})
}
