package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Apple of Eden, Isu Relic — Legendary Artifact {4} (Assassin's Creed, S82 OLD
// gap batch d123, #5466):
//
//	"{T}, Pay 4 life, Sacrifice Apple of Eden: Look at target opponent's hand
//	 and exile those cards face down. You may play those cards this turn, and
//	 mana of any type can be spent to cast them. Until end of turn, whenever you
//	 play a land or cast a spell this way, its owner draws a card. At the
//	 beginning of the next end step, return the exiled cards to their owners'
//	 hands. Activate only as a sorcery."
//
// The opponent's hand is exiled face down and linked to this Apple object
// (Game.ExileHiddenLinkedForEffect, CR 406.3, CR 607.2a): its controller, who
// looked at the cards, may go on looking at them and nobody else may. The
// source is the object the ability was activated from, so the Apple sacrificed
// as a cost still reaches what it exiled. One permission over those cards lets
// the controller play them this turn (a land with the turn's land drop and
// normal timing, CR 305.2a; a spell with its own timing), with mana of any type
// spendable on the cost (AnyType). Two delayed triggers are scheduled
// (CR 603.7): a repeating one for "whenever you play a land or cast a spell
// this way", fired by a spell cast or a land played from exile whose link names
// this Apple object (Event.ExiledWith), which makes the card's owner draw; and
// the end-step one, which returns the cards still in exile to their owners'
// hands. A card that was played has left exile and is not returned.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7849426d-895d-4dfe-a94d-b8df634618a5",
		Name:         "Apple of Eden, Isu Relic",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        "{T}, Pay 4 life, Sacrifice Apple of Eden: Look at target opponent's hand and exile those cards face down. You may play those cards this turn, and mana of any type can be spent to cast them. Until end of turn, whenever you play a land or cast a spell this way, its owner draws a card. At the beginning of the next end step, return the exiled cards to their owners' hands. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.TapCost(), effects.PayLife(4), effects.SacrificeThis()),
			SorcerySpeed: true,
			Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect:       appleOfEdenResolve,
		}},
	})
}

func appleOfEdenResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := g.SourceObjectForEffect(item)
	if !ok {
		return nil
	}
	src := game.PermissionCardRef(ref)
	var opp uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			opp = t.ID
		}
	}
	p := g.PlayerByIDForEffect(opp)
	if p == nil || p.Hand == nil || len(p.Hand.Cards) == 0 {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Hand.Cards {
		ids = append(ids, c.InstanceID)
	}
	for _, id := range ids {
		if _, err := g.ExileHiddenLinkedForEffect(src, item.Controller, id); err != nil {
			return err
		}
	}
	var landed []uuid.UUID
	var cards []game.Card
	for _, c := range g.ExiledWithForEffect(src) {
		landed = append(landed, c.InstanceID)
		cards = append(cards, *c)
	}
	if len(landed) == 0 {
		return nil
	}
	g.GrantCastPermissionToCardsForEffect(game.CastPermission{
		Player:     item.Controller,
		Zone:       game.ZoneExile,
		AnyType:    true,
		AnyColor:   true,
		Source:     src.ID,
		SourceName: "Apple of Eden, Isu Relic",
		Label:      "Apple of Eden — play a card exiled with Apple of Eden",
	}, cards)
	if err := (effects.DelayedOnEvent{
		Label:     "Apple of Eden — its owner draws a card",
		On:        []game.EventKind{game.EventCast, game.EventZoneMove},
		Condition: appleOfEdenPlayedCondition,
		Body:      appleOfEdenOwnerDraws,
		Repeats:   true,
	}).Apply(ctx); err != nil {
		return err
	}
	return effects.ScheduleDelayedTrigger{
		At:    game.StepEnd,
		Label: "Apple of Eden — return the exiled cards to their owners' hands",
		Cards: landed,
		Body:  appleOfEdenReturn,
	}.Apply(ctx)
}

// appleOfEdenPlayed is the event condition of "whenever you play a land or cast
// a spell this way": a spell its controller cast from exile, or a land they
// played from exile, whose link names the Apple object that scheduled the
// trigger.
func appleOfEdenPlayed(ev game.Event, dt *game.DelayedTrigger, _ *game.Game, _ game.EffectParams) bool {
	if ev.OldZone != game.ZoneExile || ev.ExiledWith == nil || ev.Actor != dt.Controller {
		return false
	}
	switch {
	case ev.Kind == game.EventCast:
	case ev.Kind == game.EventZoneMove && ev.NewZone == game.ZoneBattlefield && ev.Played:
	default:
		return false
	}
	return ev.ExiledWith.ID == dt.SourceObject.ID && ev.ExiledWith.Epoch == dt.SourceObject.Epoch
}

var appleOfEdenPlayedCondition = game.DelayedCondition("exiled-with/apple-of-eden-played", appleOfEdenPlayed)

// appleOfEdenOwnerDraws is "its owner draws a card": the owner of the card that
// was played (the triggering event's object, the item's payload).
var appleOfEdenOwnerDraws = game.SimpleDelayedBody("exiled-with/apple-of-eden-owner-draws", func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, id := range ctx.PayloadCards() {
		if c, ok := g.LookupCardForEffect(id); ok {
			return effects.DrawCards{Player: c.Owner, N: 1}.Apply(ctx)
		}
	}
	return nil
})

// appleOfEdenReturn is the end-step half: each listed card still in exile goes
// to its owner's hand.
var appleOfEdenReturn = game.SimpleDelayedBody("exiled-with/apple-of-eden-return", func(g *game.Game, item *game.StackItem) error {
	for _, t := range item.Targets {
		if t.Kind != game.TargetCard {
			continue
		}
		if z := g.FindCardZoneForEffect(t.ID); z != nil && z.Kind == game.ZoneExile {
			if err := g.BounceToHandForEffect(t.ID); err != nil {
				return err
			}
		}
	}
	return nil
}).PinsCards(game.ZoneExile)
