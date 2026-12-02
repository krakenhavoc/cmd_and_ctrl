package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d060_helpers.go — shared rows for the Morningtide batch d060 (#5592).

// OldD060ClashWonReturnSpell is the closing sentence of the clash spells: "Clash
// with an opponent. If you win, return <this spell> to its owner's hand." The tail
// marks the resolving spell so that its card goes to its owner's hand instead of
// its graveyard as it finishes resolving (game.ReturnResolvingSpellToHandForEffect,
// Molten Birth's exit), only when the controller won the clash (CR 701.30d). A
// copy of the spell is not a card and returns nothing (CR 707.10a). An on-disk key:
// never renamed, never reused.
var OldD060ClashWonReturnSpell = CardTail("then/old-d060-clash-won-return-spell", func(ctx *Context, o game.TailOutcome) error {
	if WonTheClash(o) {
		ctx.Game.ReturnResolvingSpellToHandForEffect(ctx.Source())
	}
	return nil
})

// OldD060ClashThenReturnSpell starts the clash whose win returns the resolving spell
// to its owner's hand.
func OldD060ClashThenReturnSpell(ctx *Context) error {
	return ClashWithAnOpponent{Then: ctx.ItemTail(OldD060ClashWonReturnSpell)}.Apply(ctx)
}

// OldD060ReinsReturn is the body of Reins of the Vinesteed's dies trigger: "you may
// return this card from your graveyard to the battlefield attached to a creature
// that shares a creature type with that creature." The trigger is optional (its
// wrapper asks); the controller then chooses, not targets (CR 303.4f), among the
// creatures on the battlefield that share a creature type with the one that died,
// as it last existed (CR 608.2h, a changeling shares with any creature that has a
// type), and that the Aura could enchant (CR 303.4j). With none, or with the Aura
// no longer in its owner's graveyard, nothing happens.
func OldD060ReinsReturn(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	reins, ok := g.LookupCardForEffect(item.SourceCardID)
	z := g.FindCardZoneForEffect(item.SourceCardID)
	if !ok || z == nil || z.Kind != game.ZoneGraveyard || reins.Owner != item.Controller {
		return nil
	}
	info, ok := ctx.TriggeringPermanent()
	if !ok {
		return nil
	}
	dead := info.Characteristic
	var hosts []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if !c.IsCreature() || c.InstanceID == item.SourceCardID {
			continue
		}
		if !oldD060SharesATypeWith(dead, c) || !CanBeAttachedTo(g, item.Controller, reins, c.InstanceID) {
			continue
		}
		hosts = append(hosts, c.InstanceID)
	}
	if len(hosts) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Reins of the Vinesteed — choose a creature that shares a creature type with the one that died; return this card attached to it",
		Cards:    hosts,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneBattlefield,
		ThenKey:  oldD060ReinsPicked,
		Carry:    []uuid.UUID{item.SourceCardID},
	})
	return nil
}

// oldD060SharesATypeWith is CR 205.3m's "shares a creature type" between a creature
// as it last existed and a creature on the battlefield now: a changeling shares
// with every creature that has a type, and a creature with no creature type shares
// with nothing.
func oldD060SharesATypeWith(dead game.Characteristic, c game.Card) bool {
	if dead.AllCreatureTypes {
		return len(game.CreatureTypesOf(&c)) > 0
	}
	for _, t := range dead.Subtypes {
		if game.IsCreatureType(t) && c.HasSubtype(t) {
			return true
		}
	}
	return false
}

// oldD060ReinsPicked puts the Aura onto the battlefield attached to the chosen
// creature, if both are still where they were and the Aura could still enchant it.
// An on-disk key: never renamed, never reused.
var oldD060ReinsPicked = game.RegisterChooseCardsThen("choose-cards/old-d060-reins-of-the-vinesteed", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || len(r.Carry) == 0 {
		return nil
	}
	reinsID, host := r.Carry[0], r.Picked[0]
	z := g.FindCardZoneForEffect(reinsID)
	reins, ok := g.LookupCardForEffect(reinsID)
	if z == nil || z.Kind != game.ZoneGraveyard || !ok || !OnBattlefield(g, host) || !CanBeAttachedTo(g, r.Chooser, reins, host) {
		return nil
	}
	return g.PutOntoBattlefieldTogetherKeyedForEffect([]game.BatchEntry{{CardID: reinsID, From: game.ZoneGraveyard}},
		game.ZoneEntryOptions{Controller: r.Chooser, AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host}},
		game.KeyedTail{})
})
