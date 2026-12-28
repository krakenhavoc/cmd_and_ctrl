package game

import "github.com/google/uuid"

// own_hand.go — whose hand a card was cast or played from. A zone kind says
// only "a hand", and a card can be cast out of another player's (Sen
// Triplets, Silent-Blade Oni), so "from your hand" and "from anywhere other
// than their hand" also ask who owns the card: a hand holds only its owner's
// cards (CR 400.3), a CR 707.12 copy included.

// FromOwnHand reports whether `player` casting or playing a card `owner` owns
// out of `zone` takes it from their own hand. An unknown player or owner reads
// as the ordinary case, their own.
func FromOwnHand(player, owner uuid.UUID, zone ZoneKind) bool {
	return zone == ZoneHand && (player == owner || player == uuid.Nil || owner == uuid.Nil)
}

// PlayedFromOwnHandForEffect is FromOwnHand for an EventCast or a land play's
// EventZoneMove: the actor cast or played the card from their own hand. A card
// no longer in the game (a copy that ceased to exist) reads as their own.
//
// Caller must hold g.mu (read or write).
func (g *Game) PlayedFromOwnHandForEffect(ev Event) bool {
	if ev.OldZone != ZoneHand {
		return false
	}
	c := g.findCardByIDLocked(ev.CardID)
	return c == nil || FromOwnHand(ev.Actor, c.Owner, ev.OldZone)
}

// PlayedFromElsewhereForEffect is "from anywhere other than their hand" for
// the same events: another player's hand counts. An event with no recorded
// origin reads as the hand, the answer that cannot over-fire.
//
// Caller must hold g.mu (read or write).
func (g *Game) PlayedFromElsewhereForEffect(ev Event) bool {
	return ev.OldZone != "" && !g.PlayedFromOwnHandForEffect(ev)
}

// SpellCastFromYourHandForEffect is "if this spell was cast from your hand" of
// a spell on the stack: "you" is its controller. False for a copy, which was
// not cast (CR 707.10).
//
// Caller must hold g.mu (read or write).
func (g *Game) SpellCastFromYourHandForEffect(item *StackItem) bool {
	if item == nil {
		return false
	}
	owner := uuid.Nil
	if c := g.findCardByIDLocked(item.SourceCardID); c != nil {
		owner = c.Owner
	}
	return spellCastFromYourHand(owner, item)
}

func spellCastFromYourHand(owner uuid.UUID, item *StackItem) bool {
	return item != nil && !item.IsCopy && FromOwnHand(item.Controller, owner, item.CastFromZone)
}

// CastFromHandBy reports whether `player` cast the spell that became this
// permanent from their own hand (CR 400.7d).
func (c Card) CastFromHandBy(player uuid.UUID) bool {
	return player != uuid.Nil && c.Provenance.Caster == player && FromOwnHand(player, c.Owner, c.Provenance.FromZone)
}

// FromOwnHand reports whether the spell is being cast from its caster's hand.
func (q CostQuery) FromOwnHand() bool {
	return FromOwnHand(q.Controller, q.Card.Owner, q.FromZone)
}

// FromOwnHand reports whether the spell is being cast from its caster's hand.
func (q CastQuery) FromOwnHand() bool {
	return FromOwnHand(q.Controller, q.Card.Owner, q.FromZone)
}

// FromOwnHand reports whether the land is being played from its player's hand.
func (q LandPlayQuery) FromOwnHand() bool {
	return FromOwnHand(q.Player, q.Card.Owner, q.FromZone)
}
