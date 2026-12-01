package game

import "github.com/google/uuid"

// next_destroy_removes_damage.go — "The next time target land would be
// destroyed this turn, remove all damage marked on it instead" (Pyramids,
// S82 second pass, #5641).
//
// A destruction-replacement effect (CR 614.1a: "Effects that use the word
// 'instead' are replacement effects") that a resolving ability creates and
// that outlives it, so it is a scoped record, pinned to the permanent it
// protects (CR 400.7) and ending at cleanup (CR 514.2).
//
// WHY IT IS NOT A REGENERATION SHIELD. CR 614.8 defines regeneration as
// "instead remove all damage marked on it and its controller taps it. If
// it's an attacking or blocking creature, remove it from combat." This
// effect does only the first of those three things: the permanent is not
// tapped and stays in combat. And it is not a regeneration at all, so
// "can't be regenerated" (CR 701.19c) does not stop it, and it is not
// counted as one by a "when it regenerates" rider. Both live beside each
// other in the CR 616 gather: a land with a regeneration shield and this
// record lets its controller pick which applies (CR 616.1).
//
// WHAT IT REPLACES. A destruction (CR 701.8a: "To destroy a permanent,
// move it from the battlefield to its owner's graveyard"), and only that:
// ReplacementEvent.Destruction, the flag the destroy routes and the
// lethal-damage state-based action set. A sacrifice, a zero-toughness
// death, an exile or a bounce is not one and never meets it.
//
// WHAT IT DOES. The destruction is cancelled, so the permanent never
// leaves, nothing dies and no leaves-the-battlefield trigger sees it; all
// damage marked on it is removed (CR 120.6) through clearBattlefieldDamage,
// the same clearing the cleanup step and regeneration use, deathtouch mark
// included, so the state-based action does not destroy it again at once.
//
// "THE NEXT TIME". One destruction spends it: the record is dropped as it
// applies (copy on write, so an undo rewinds it). A second destruction the
// same turn destroys the permanent. The mod kind is an on-disk identity:
// never renamed, never reused.

// ModNextDestroyRemovesDamage is "the next time <that permanent> would be
// destroyed this turn, remove all damage marked on it instead". Pinned to
// the permanent, with PinnedTo the duration (CR 400.7, 514.2). A
// replacement, read by the replacement gather. Reads nothing.
const ModNextDestroyRemovesDamage ModKind = "nextDestroyRemovesDamage"

// NextDestroyRemovesDamageThisTurnForEffect registers Pyramids' second
// mode on the permanent `cardID`: the next time it would be destroyed
// this turn, all damage marked on it is removed instead. Two resolutions
// make two records, each spent by its own destruction. Returns false,
// registering nothing, for a card that is not on the battlefield.
//
// Caller must hold g.mu (write) — every caller is a resolving effect.
func (g *Game) NextDestroyRemovesDamageThisTurnForEffect(sourceID, cardID uuid.UUID, label string) bool {
	affected := g.PinnedObjectsLocked(cardID)
	if len(affected) == 0 {
		return false
	}
	return g.appendScopedEffectLocked(sourceID, affected, ScopeNone, uuid.Nil,
		[]Mod{{Kind: ModNextDestroyRemovesDamage}}, g.PinnedTo(g.UntilEndOfTurnDuration(), cardID),
		label, timeNowUnixNano())
}

// nextDestroyRemovesDamageAppliesLocked is the kind's AppliesTo: a
// destruction (CR 701.8a) of the permanent the record is pinned to, still
// the same object (CR 400.7), that nothing has cancelled already.
//
// Caller must hold g.mu.
func nextDestroyRemovesDamageAppliesLocked(g *Game, e ScopedEffect, ev *ReplacementEvent) bool {
	if ev.Kind != RepEventMove || !ev.Destruction || ev.Canceled || ev.OldZone != ZoneBattlefield {
		return false
	}
	return scopedAffectsLiveObjectLocked(g, e, ev.CardID)
}

// applyNextDestroyRemovesDamageLocked is the kind's Replace: the record is
// spent first, so a re-entry cannot use it twice; the destruction is
// cancelled and the damage marked on the permanent removed (CR 120.6).
//
// Caller must hold g.mu (write).
func (g *Game) applyNextDestroyRemovesDamageLocked(e ScopedEffect, mod int, ev *ReplacementEvent) {
	g.setShieldChargeLocked(e.Seq, mod, 0)
	ev.Cancel()
	if c := findBattlefieldCard(g, ev.CardID); c != nil {
		clearBattlefieldDamage(c)
	}
}

// NextDestroyRemovesDamageOn reports how many unspent records protect the
// permanent `cardID` now — for tests and the view.
//
// Caller must hold g.mu (read or write).
func (g *Game) NextDestroyRemovesDamageOn(cardID uuid.UUID) int {
	n := 0
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Scope == ScopeNone && scopedEffectHasMod(e, ModNextDestroyRemovesDamage) && scopedAffectsLiveObjectLocked(g, *e, cardID) {
			n++
		}
	}
	return n
}
