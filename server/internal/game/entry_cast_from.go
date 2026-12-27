package game

import "github.com/google/uuid"

// entry_cast_from.go — S82 GAP batch 6 (#5948): "wasn't cast from your hand"
// asked inside a CR 614 entry window.

// EntryCastFromHandForEffect reports whether the permanent an entry event is
// turning a resolving spell into was cast from its caster's hand: the spell's
// CastFromZone and the card's owner, read inside the window, before
// CastProvenance is stamped on the permanent (EntryAltCostForEffect's moment). False for every entry that is not a
// resolving spell (a reanimation, a flicker, a card put onto the battlefield, a
// token) and for a spell cast from any other zone, so Venser's "wasn't cast
// from your hand" is its negation.
//
// Caller must hold g.mu (read or write).
func (g *Game) EntryCastFromHandForEffect(ev *ReplacementEvent) bool {
	if ev == nil || ev.stackItem == nil {
		return false
	}
	owner := uuid.Nil
	if c := g.findCardByIDLocked(ev.CardID); c != nil {
		owner = c.Owner
	}
	return FromOwnHand(spellCasterOf(ev.stackItem), owner, ev.stackItem.CastFromZone)
}

// EntrySpellCastFromForEffect is the zone the resolving spell an entry event
// is turning into a permanent was cast from, and the player who cast it
// (its controller): Starting Town NPC's "each creature card you cast from
// exile enters ... with an additional +1/+1 counter" (S11-09). ok is false
// for every entry that is not a resolving spell and for a copy of a spell,
// which was not cast.
//
// Caller must hold g.mu (read or write).
func (g *Game) EntrySpellCastFromForEffect(ev *ReplacementEvent) (zone ZoneKind, caster uuid.UUID, ok bool) {
	if ev == nil || ev.stackItem == nil || ev.stackItem.IsCopy {
		return "", uuid.Nil, false
	}
	return ev.stackItem.CastFromZone, ev.stackItem.Controller, true
}
