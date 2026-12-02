package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Massimo, the Magician — Legendary Creature — Cat Wizard {U}{R}{W}, 3/2
// (Mystery Booster Commander, S82 gap batch d126, #5460):
//
//	"Whenever Massimo or another creature you control enters, exile up to
//	 one target instant or sorcery card with mana value 1 from your
//	 graveyard. If a card is exiled this way, that creature gains
//	 'Whenever this creature deals combat damage to a player, copy the
//	 exiled card. You may cast the copy without paying its mana cost.'"
//
// The exile is linked (CR 607.2a) to the creature that entered, the object
// the granted ability will sit on, so "the exiled card" the grant copies is
// the card exiled with that creature, read as the grant triggers. The grant
// is a layer-6 ability bundle with no stated duration (CR 611.2a), pinned to
// the entered object (CR 400.7): a creature that left and came back is new
// and has neither the ability nor the link. Both halves run only for a card
// that really reached exile (the keyed tail), and the grant only if that
// creature is still the one that entered. The copy is made and offered by
// CopyAndCast with the cost waived (CR 707.12, CR 118.9); a copy not cast
// ceases to exist and the original stays exiled for the next trigger.
//
// No simplification.
func init() {
	trigger := effects.Targeting(
		effects.On(game.EventETB, massimoACreatureYouControlEntered,
			"Massimo, the Magician — exile up to one target instant or sorcery card with mana value 1 from your graveyard; if you do, that creature gains the copy ability",
			massimoResolve),
		effects.TargetCardInGraveyard("up to one target instant or sorcery card with mana value 1 from your graveyard",
			effects.YouOwn(), effects.Or(effects.Instant(), effects.Sorcery()), effects.ManaValueIs(1)).WithCount(0, 1))
	effects.Register(effects.Spec{
		OracleID:     "aa27c281-b909-4274-8216-6fd0be78b3c9",
		Name:         "Massimo, the Magician",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{trigger},
		Grants: []effects.AbilityGrant{{
			Key: massimoGrantKey,
			Triggered: []game.TriggeredAbility{
				effects.WheneverThisDealsCombatDamageToAPlayer(
					"Whenever this creature deals combat damage to a player, copy the exiled card. You may cast the copy without paying its mana cost.",
					massimoCopyTheExiledCard),
			},
			Text: "Whenever this creature deals combat damage to a player, copy the exiled card. You may cast the copy without paying its mana cost.",
		}},
	})
}

// massimoGrantKey is the granted bundle's key. An on-disk identity: never
// renamed, never reused.
const massimoGrantKey = "massimo-the-magician/copy-the-exiled-card"

// massimoACreatureYouControlEntered is "Massimo or another creature you
// control enters": any creature that entered under the source's controller.
func massimoACreatureYouControlEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
	return ok && c.IsCreature()
}

// massimoResolve exiles the target, linked to the creature that entered.
func massimoResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok || item.Trigger == nil {
		return nil
	}
	entered := item.Trigger.Event.CardID
	if !effects.OnBattlefield(g, entered) {
		// It is gone, so there is no object to link or to give the ability
		// to; the card is still exiled ("if a card is exiled this way").
		return g.ExileCardForEffect(id)
	}
	ref := game.ObjectRef{ID: entered, Epoch: g.ObjectEpochForEffect(entered)}
	return g.ExileLinkedKeyedForEffect(ref, []uuid.UUID{id}, ctx.ItemTail(massimoExiled))
}

// massimoExiled is the grant, told which cards reached exile. An on-disk
// key: never renamed, never reused.
var massimoExiled = effects.CardTail("massimo-the-magician/exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	entered := ctx.Item.Trigger.Event.CardID
	if !effects.OnBattlefield(ctx.Game, entered) {
		return nil
	}
	exiled, ok := ctx.Game.LookupCardForEffect(o.IDs[0])
	if !ok || exiled.ExiledWith.ID != entered {
		return nil
	}
	return effects.GrantAbilitiesFor{
		Target:   entered,
		Keys:     []string{massimoGrantKey},
		Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), entered),
		Label:    "Massimo, the Magician — gains the copy ability",
	}.Apply(ctx)
})

// massimoCopyTheExiledCard is the granted ability's resolution: copy the card
// most recently exiled with this creature, if it is still in exile, and offer
// a free cast of the copy.
func massimoCopyTheExiledCard(g *game.Game, item *game.StackItem) error {
	host, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok {
		return nil
	}
	linked := effects.Cmdr2S36CardsExiledWithThis(g, &host)
	if len(linked) == 0 {
		return nil
	}
	last := linked[len(linked)-1]
	return effects.CopyAndCast{Cards: []uuid.UUID{last.InstanceID}, Free: true}.Apply(effects.NewContext(g, item))
}
