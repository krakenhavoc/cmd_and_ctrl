package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d022_helpers.go — Odyssey, gap batch d022 (#5613): Spiritualize and
// Steam Vines.

// Spiritualize's retired condition, kept with its body below for a delayed
// trigger restored from an older save (GainThatMuchWheneverItDealsDamageThisTurn
// replaced them): "whenever target creature deals damage", once per event. The
// damage event's source is the creature named in the delayed trigger's
// parameters as the object it was (CR 400.7), and the damage is more than zero.
var _ = game.DelayedCondition("damage/old-d022-the-named-creature-deals-damage",
	func(ev game.Event, _ *game.DelayedTrigger, g *game.Game, p game.EffectParams) bool {
		if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || ev.Source != p.Object.ID {
			return false
		}
		c, ok := g.LookupCardForEffect(p.Object.ID)
		return ok && c.ObjectEpoch == p.Object.Epoch
	})

// Spiritualize's retired body: "you gain that much life": the amount of the
// damage that was dealt, read off the event as the trigger fired, to the
// controller of the delayed ability.
var _ = game.SimpleDelayedBody("old-d022/spiritualize-gain-that-much", func(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
		return nil
	}
	return GainLife{Player: item.Controller, Amount: item.Trigger.Event.Amount}.Apply(NewContext(g, item))
})

// OldD022SteamVines is Steam Vines's trigger body: "destroy it and this Aura
// deals 1 damage to that land's controller. That player attaches this Aura to a
// land of their choice." The land's controller is read before it is destroyed.
// The attach is a keyed tail after the destruction, so the lands offered are
// the ones on the battlefield once it is settled; it is not optional.
func OldD022SteamVines(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := NewContext(g, item)
	land, controller, ok := enchantedLandToDestroy(ctx)
	if !ok {
		return nil
	}
	if err := (DealDamage{Source: item.SourceCardID, Target: controller, Amount: 1}).Apply(ctx); err != nil {
		return err
	}
	return g.DestroyPermanentsKeyedForEffect(land, WithCarry(ctx.ItemTail(oldD022SteamVinesOffer), controller))
}

// enchantedLandToDestroy is the land that became tapped, to destroy, and
// "that land's controller". A land that has left, or come back as a new
// object, is not destroyed, and its controller is the last it had
// (CR 400.7, 608.2h).
func enchantedLandToDestroy(ctx *Context) (land []uuid.UUID, controller uuid.UUID, ok bool) {
	it, ok := ctx.TriggerSubjectInfo()
	if !ok {
		return nil, uuid.Nil, false
	}
	if id := ctx.Trigger().Event.CardID; ctx.TriggerSubjectHere(id) {
		land = []uuid.UUID{id}
	}
	return land, it.Controller, true
}

// oldD022SteamVinesOffer asks the destroyed land's controller where the Aura
// goes. An on-disk key: never renamed, never reused.
var oldD022SteamVinesOffer = CardTail("then/old-d022-steam-vines-offer", func(ctx *Context, o game.TailOutcome) error {
	owner := TailCarry0(o)
	g := ctx.Game
	if owner == uuid.Nil || !OnBattlefield(g, ctx.Source()) {
		return nil
	}
	var lands []uuid.UUID
	for _, b := range g.BattlefieldCardsForEffect() {
		if b.IsLand() && g.AttachLegalForEffect(ctx.Source(), b.InstanceID) {
			lands = append(lands, b.InstanceID)
		}
	}
	if len(lands) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  owner,
		Source:   ctx.Source(),
		Question: "Steam Vines — attach it to a land of your choice",
		Cards:    lands,
		Min:      1,
		Max:      1,
		ThenKey:  oldD022SteamVinesChosen,
		LiveZone: game.ZoneBattlefield,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
})

var oldD022SteamVinesChosen = AskedPick("choose-cards/old-d022-steam-vines-attach", func(ctx *Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 || !OnBattlefield(ctx.Game, r.Source) {
		return nil
	}
	if !ctx.Game.AttachLegalForEffect(r.Source, r.Picked[0]) {
		return nil
	}
	return ctx.Game.AttachForEffect(r.Source, game.TargetRef{Kind: game.TargetCard, ID: r.Picked[0]})
})

// OldD022ProtectionWard is Tattoo Ward's "Enchanted creature has protection from
// enchantments. This effect doesn't remove this Aura." (CR 702.16n): the
// protection instance is minted with the Aura's own id, so the CR 704.5m check
// passes over it for this Aura alone. `quality` is the plural type word.
func OldD022ProtectionWard(quality string) game.StaticAbility {
	return game.StaticAbility{
		Layer:     game.Layer6Ability,
		Label:     "Enchanted creature has protection from " + quality + ". This effect doesn't remove this Aura.",
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			tok := game.ProtectionSparingAura("protection from "+quality, source.InstanceID)
			c.Abilities = game.AppendKeywordAbility(c.Abilities, tok)
		},
	}
}
