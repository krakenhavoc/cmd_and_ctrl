package game

import (
	"slices"

	"github.com/google/uuid"
)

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
// enters as (the statics above, and Mystic Reflection's one-shot). When the
// card's own choice already had it enter as a copy, this one is applied after it:
// what that choice's exception did besides copying doesn't happen (CR 707.9e),
// and neither does its "when you do" (CR 707.9g), which the entering card
// declared on the event.
//
// Caller must hold g.mu (write).
func (g *Game) enterAsCopyLocked(ev *ReplacementEvent, values PrintedValues, from uuid.UUID) {
	ev.takeEntryCounters(ev.copyExceptCounters)
	ev.copyExceptCounters = nil
	ev.reflexiveAfterMove = slices.DeleteFunc(slices.Clone(ev.reflexiveAfterMove), func(r reflexiveMoveInstruction) bool {
		return r.Source == ev.CardID
	})
	g.wearEntryCopyLocked(ev, values, true)
	ev.copySourceID = from
	ev.copyUntilEndOfTurn = false
	ev.copyUntilTurnedFaceDown = false
}

// wearEntryCopyLocked settles what the entry enters as a copy of. The card's
// own "enters with counters" text was already counted onto the event, off the
// way its spell was cast (applyCastEntryCountersLocked). It is text the
// permanent will not have (CR 614.12, 616.1f), so its counters come off again
// and the copied card's are counted instead (CR 707.5).
//
// readsX is whether a copied clause reads this spell's X. A card's own "you
// may have this enter as a copy" says no: the rulings on Clone, Altered Ego
// and Mockingbird make the copied card's X 0.
//
// Caller must hold g.mu (write).
func (g *Game) wearEntryCopyLocked(ev *ReplacementEvent, values PrintedValues, readsX bool) {
	ev.takeEntryCounters(g.ownCastCountersLocked(ev, true))
	ev.EntersAsCopyOf = &values
	for name, n := range g.ownCastCountersLocked(ev, readsX) {
		ev.AddCounterAtETB(name, n)
	}
}

// takeEntryCounters takes `counters` off what the permanent enters with.
func (ev *ReplacementEvent) takeEntryCounters(counters map[string]int) {
	for name, n := range counters {
		if left := ev.EntersWithCounters[name] - n; left > 0 {
			ev.EntersWithCounters[name] = left
		} else {
			delete(ev.EntersWithCounters, name)
		}
	}
}

// ownCastCountersLocked is what the entering permanent's own "enters with
// counters" text gives it for how its spell was cast: the card's, or the
// copied card's once the entry has a copy to wear. Nil for an entry that is no
// spell.
//
// A copied clause reads the mana spent on this spell (the rulings on Chamber
// Sentry and Springmantle Cleric), whether it escaped (CR 702.138b, a fact about
// the spell), and its X (CR 107.3m; see copyReadsX). It doesn't read an additional
// cost or any other alternative cost: "if its impending cost was paid" is linked
// to the cost printed beside it (CR 607.5, 707.7).
//
// Caller must hold g.mu.
func (g *Game) ownCastCountersLocked(ev *ReplacementEvent, copyReadsX bool) map[string]int {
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
	// The token of a copied spell has no stack item left, and carries the cost.
	altCost := card.Provenance.AltCost
	if ev.stackItem != nil {
		altCost = ev.stackItem.AltCost
	}
	if ev.EntersAsCopyOf != nil {
		card.applyCopy(*ev.EntersAsCopyOf, Card{})
		cast.Kicked, cast.KickersPaid, cast.Beheld = 0, nil, 0
		if altCost != AltCostKeyEscape {
			altCost = ""
		}
		if !copyReadsX {
			cast.X = 0
		}
	}
	return g.ownEntryCountersLocked(ev, card, altCost, cast)
}

// ownEntryCountersLocked counts every "enters with counters" ability of the
// entering permanent that reads how its spell was cast: sunburst, the
// EntersWithCountersFromCast clauses, and the counters of the alternative cost
// `altCost` (escape, impending). `card` is the permanent as it would enter.
// Nil when it would have none of its own abilities (CR 614.12).
//
// Caller must hold g.mu (write).
func (g *Game) ownEntryCountersLocked(ev *ReplacementEvent, card Card, altCost string, cast CastCounts) map[string]int {
	out := map[string]int{}
	add := func(kind string, n int) {
		if kind != "" && n > 0 {
			out[kind] += n
		}
	}
	look := g.entryLookAheadLocked(ev)
	add(sunburstCounterFor(card), look.sunburst*cast.ColorsSpent)
	if look.ownRemoved {
		return out
	}
	if alt := AlternativeCostByKey(CatalogKey(card), altCost); alt != nil {
		add(alt.EntersWithCounterName, alt.EntersWithCounterCount)
	}
	for _, clause := range EntersWithCountersFromCastFor(CatalogKey(card)) {
		if clause.Count != nil {
			add(clause.Kind, clause.Count(cast))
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
