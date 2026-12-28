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
// for every entry that is not a resolving spell and for a copy put onto the
// stack, which was not cast (CR 707.10). A copy that was cast (CR 707.12)
// answers like any other spell.
//
// Caller must hold g.mu (read or write).
func (g *Game) EntrySpellCastFromForEffect(ev *ReplacementEvent) (zone ZoneKind, caster uuid.UUID, ok bool) {
	if ev == nil || !ev.stackItem.WasCast() {
		return "", uuid.Nil, false
	}
	return ev.stackItem.CastFromZone, ev.stackItem.Controller, true
}

// EntryWasCastForEffect reports whether an entry event is a spell that was
// cast becoming a permanent: a card coming off the stack, or the token a
// copy that was cast (CR 707.12) becomes, which arrives from no zone (CR
// 608.3f). False for the token of a copy put onto the stack, which was not
// cast (CR 707.10), and for everything put onto the battlefield.
//
// Caller must hold g.mu (read or write).
func (g *Game) EntryWasCastForEffect(ev *ReplacementEvent) bool {
	return ev != nil && (ev.OldZone == ZoneStack || ev.stackItem.WasCast())
}
