package game

import "github.com/google/uuid"

// enter_as_copy_static.go — #6262: a permanent's static "creatures you
// control enter as a copy of <a permanent>" (Essence of the Wild's "of
// this creature", Infinite Reflection's "of enchanted creature").
//
// CR 614.1c: "[This permanent] enters as . . ." is a replacement effect;
// here it is another permanent's, applied to each creature entering under
// its controller. The entering permanent wears the copiable values of the
// named permanent as they are when it enters (CR 707.2), with whatever
// that permanent gained as part of its own copying (CR 707.9a): a creature
// entering as a copy of Essence of the Wild is an Essence of the Wild, with
// Essence's static of its own.
//
// It is the static sibling of Mystic Reflection's one-shot record
// (scoped_enter_as_copies.go, #6160) and lands through the same field a
// Clone's own choice does (ReplacementEvent.EntersAsCopyOf), so the entry
// path, the look-ahead (CR 614.12) and the copy event are shared. The
// catalog declares the replacement (effects.CreaturesYouControlEnterAs
// CopyOfThis and its enchanted-creature sibling) and calls the method
// below from its Replace.

// EnterAsCopyOfPermanentForEffect makes the entering permanent enter as a
// copy of the permanent `id` (CR 614.1c, CR 707.2). It reports false and
// changes nothing when the event is not an entry onto the battlefield or
// `id` is not a permanent on the battlefield.
//
// Caller must hold g.mu (write) — every caller is a replacement's Replace.
func (ev *ReplacementEvent) EnterAsCopyOfPermanentForEffect(g *Game, id uuid.UUID) bool {
	if ev == nil || g == nil || ev.Kind != RepEventMove || ev.NewZone != ZoneBattlefield || id == uuid.Nil {
		return false
	}
	src, ok := g.battlefieldCardLocked(id)
	if !ok {
		return false
	}
	g.enterAsCopyLocked(ev, SingleFacedCopiableValuesOf(*src), id)
	return true
}

// EnterAsCopyOfValuesForEffect makes the entering permanent enter as a copy
// of a card that is not on the battlefield, by its copiable values (S82 GAP8
// seam S8-03, #6479: The Inspector Inspector's "enter as a copy of Thraben
// Inspector", the catalog template, CR 707.13). No object is copied, so the
// copy event names none. It reports false and changes nothing when the event
// is not an entry onto the battlefield.
//
// Caller must hold g.mu (write) — every caller is a replacement's Replace.
func (ev *ReplacementEvent) EnterAsCopyOfValuesForEffect(g *Game, values PrintedValues) bool {
	if ev == nil || g == nil || ev.Kind != RepEventMove || ev.NewZone != ZoneBattlefield {
		return false
	}
	g.enterAsCopyLocked(ev, values.Clone(), uuid.Nil)
	return true
}

// enterAsCopyLocked gives an entry the copy another object's effect says it
// enters as (the statics above, and Mystic Reflection's one-shot). The card's
// own "enters with counters" clause was already counted onto the event, off
// the way its spell was cast (applyCastEntryCountersLocked). It is text the
// permanent will not have (CR 614.12, 616.1f), so its counters come off again
// and the copied card's clause is counted instead.
//
// Caller must hold g.mu (write).
func (g *Game) enterAsCopyLocked(ev *ReplacementEvent, values PrintedValues, from uuid.UUID) {
	for name, n := range g.ownCastCountersLocked(ev) {
		if left := ev.EntersWithCounters[name] - n; left > 0 {
			ev.EntersWithCounters[name] = left
		} else {
			delete(ev.EntersWithCounters, name)
		}
	}
	ev.EntersAsCopyOf = &values
	ev.copySourceID = from
	ev.copyUntilEndOfTurn = false
	ev.copyUntilTurnedFaceDown = false
	for name, n := range g.ownCastCountersLocked(ev) {
		ev.AddCounterAtETB(name, n)
	}
}

// ownCastCountersLocked is what the entering permanent's own
// EntersWithCountersFromCast clauses give it: the card's, or the copied card's
// once the entry has a copy to wear. A copied clause reads the spell's X
// (CR 107.3m) and its mana, but not its additional costs, which are linked to
// the card that printed them (CR 607.5). Nil for an entry that is no spell.
//
// Caller must hold g.mu.
func (g *Game) ownCastCountersLocked(ev *ReplacementEvent) map[string]int {
	var card Card
	if ev.stackItem != nil {
		card, _ = g.cardInZoneLocked(g.Stack, ev.CardID)
	}
	if card.InstanceID == uuid.Nil {
		token, ok := g.enteringTokenLocked(ev.CardID)
		if !ok || (ev.stackItem == nil && !token.Provenance.Any()) {
			return nil
		}
		card = token
	}
	cast := g.EntryCastCountsForEffect(ev)
	if ev.EntersAsCopyOf != nil {
		card.applyCopy(*ev.EntersAsCopyOf, Card{})
		cast.Kicked, cast.KickersPaid, cast.Beheld = 0, nil, 0
	}
	clauses := EntersWithCountersFromCastFor(CatalogKey(card))
	if len(clauses) == 0 || g.entryLookAheadLocked(ev).ownRemoved {
		return nil
	}
	out := map[string]int{}
	for _, clause := range clauses {
		if clause.Count == nil {
			continue
		}
		if n := clause.Count(cast); n > 0 {
			out[clause.Kind] += n
		}
	}
	return out
}

// EnteringAsCreatureForEffect reports whether the permanent this entry is
// moving onto the battlefield is a creature as it would exist there
// (CR 614.12): a copy it has already been told to enter as is what it is.
//
// Caller must hold g.mu.
func (ev *ReplacementEvent) EnteringAsCreatureForEffect(g *Game) bool {
	if ev == nil || g == nil || ev.Kind != RepEventMove || ev.NewZone != ZoneBattlefield || ev.Canceled {
		return false
	}
	if v := ev.EntersAsCopyOf; v != nil {
		return v.HasCardType("Creature")
	}
	entering, ok := g.LookupCardForEffect(ev.CardID)
	return ok && entering.IsCreature()
}
