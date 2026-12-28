package game

import "github.com/google/uuid"

// cant_have_counters.go is #4692: "Enchanted creature … can't have
// counters put on it" (Blossombind).
//
// A prohibition, not a replacement. CR 101.2: "can't" beats every
// instruction to put a counter, so the placement simply does not happen,
// and because there is no event there is nothing for a CR 614 counter
// replacement to see: Doubling Season, Hardened Scales and Vizier of
// Remedies never apply, no CR 616 ordering question is asked, and
// nothing triggers on "whenever one or more counters are put". Removing
// counters is untouched; the permanent keeps the ones it already has.
//
// The flag is Characteristic.CantHaveCounters, written by an ordinary
// layer-6 static of the restricting permanent (the Aura's, for
// Blossombind), so it ends the moment the Aura leaves and a "loses all
// abilities" on the creature does not lift it. It is read in these
// places, one predicate each, so nothing offers what the engine refuses
// (#544):
//
//   - Every placement door. counterPlacementRefusedLocked is asked
//     before the CR 614 window opens: AddCounterByKeyedForEffect and
//     the starting-loyalty stamp (placeCountersThroughReplacementsLocked),
//     every cost, Saga and mana-ability placement
//     (addCounterMustSettleNowLocked), and a damage result's -1/-1
//     counters from wither or infect (placeDamageResultCountersLocked,
//     CR 120.3d). Entering with counters (CR 122.6) and proliferate's
//     placements go through the first of these. A refused placement is
//     a terminal outcome told zero, so "move a counter" puts nothing
//     on and so removes nothing from the first object (CR 122.5), and
//     the resume of a placement that paused on a CR 616 prompt asks
//     again before it lands (applyResolvedCounterThenLocked).
//   - ENTERING with counters (#7884). The permanent has no layer cache of
//     its own while those land, so the entry's CR 614.12 look-ahead
//     answers (entryRefusesCounterLocked), as it would exist on the
//     battlefield. Riot then gives haste and tribute can't be paid.
//   - The counter door itself, applyCounterByLocked, which refuses a
//     placement that reached it any other way (a sandbox edit, a
//     face-down turn's counter).
//   - COSTS (CR 118.3). A cost that puts a counter on it can't be paid:
//     Devoted Druid's (canPlaceCounterLocked), a +N loyalty cost (the
//     activation's CR 606.6 check and the enumerator's), and a blight
//     cost can't choose it (BlightOptionsForEffect,
//     validateBlightCreatureLocked; CR 701.68b).
//   - PROLIFERATE's choices leave it out (ProliferateCandidatesForEffect),
//     since choosing it would give it nothing.
//
// The view ships it as `cant_have_counters` on the card.

// cantHaveCountersLocked reports whether `c`, a permanent on the
// battlefield, can't have counters put on it right now. False for nil
// and for a card in any other zone.
//
// Reads the effective characteristic, so the caller relies on fresh
// layers, as every other static gate does. Caller must hold g.mu.
func (g *Game) cantHaveCountersLocked(c *Card) bool {
	if c == nil || g.Battlefield == nil || !g.Battlefield.Contains(c.InstanceID) {
		return false
	}
	if g.landingEntryCounters == c.InstanceID {
		// Its entry has answered already (entryRefusesCounterLocked), and
		// a Solemnity that entered beside it does not count.
		return false
	}
	return effectiveOf(c).refusesCounters()
}

// refusesCounters is the prohibition as the layer pass left it: a static's
// flag or the restriction bit.
func (e Characteristic) refusesCounters() bool {
	return e.CantHaveCounters || e.ExtraRestrictions.Has(ObjectCantHaveCounters)
}

// cantHaveCounterKindLocked is cantHaveCountersLocked for one kind of counter:
// the whole prohibition, the +1/+1-only one (Blightbeetle's "creatures your
// opponents control can't have +1/+1 counters put on them") or the -1/-1-only
// one (Melira, Sylvok Outcast's "creatures you control can't have -1/-1
// counters put on them").
func (g *Game) cantHaveCounterKindLocked(c *Card, kind string) bool {
	if g.cantHaveCountersLocked(c) {
		return true
	}
	if kind != CounterPlusOne && kind != CounterMinusOne {
		return false
	}
	if c == nil || g.Battlefield == nil || g.landingEntryCounters == c.InstanceID || !g.Battlefield.Contains(c.InstanceID) {
		return false
	}
	if kind == CounterMinusOne {
		return c.Effective().CantHaveMinusOneCounters
	}
	return c.Effective().CantHavePlusOneCounters
}

// counterPlacementRefusedLocked reports whether `ev` is a counter
// PLACEMENT (a positive delta) onto a permanent that can't have counters
// put on it, or poison counters for a player who can't get any. Caller must hold g.mu.
func (g *Game) counterPlacementRefusedLocked(ev *ReplacementEvent) bool {
	if ev == nil || ev.Kind != RepEventCounter || ev.CounterDelta <= 0 {
		return false
	}
	if ev.CounterPlayer != uuid.Nil {
		// A PLAYER placement: Melira's "can't get additional poison
		// counters this turn" refuses poison (cant_get_poison.go), and
		// "can't get counters" every kind (cant_get_counters.go).
		if ev.CounterName == CounterPoison && g.teamCantGetPoisonLocked(ev.CounterPlayer) {
			return true
		}
		return g.playerCantGetCountersLocked(ev.CounterPlayer)
	}
	// An earlier step of this resolution may have made the permanent, or the
	// source of the prohibition, what it is now.
	g.freshForEffectLocked()
	return g.cantHaveCounterKindLocked(findBattlefieldCard(g, ev.CounterTarget), ev.CounterName)
}

// entryRefusesCounterLocked reports whether the permanent `ev` puts onto the
// battlefield enters without the `kind` counters it would enter with,
// because counters can't be put on it (#7884). Solemnity's ruling
// (2017-07-14): it "stops counters from being put on an artifact, creature,
// enchantment, or land as it enters the battlefield". The answer is the
// CR 614.12 look-ahead's, so a type, a controller or a prohibition the
// permanent would only have on the battlefield counts, and a Solemnity
// entering at the same time does not ("Solemnity doesn't stop it from
// getting those counters").
//
// `entered` is the permanent once it has landed, uuid.Nil inside the entry
// window. After the landing the answer the window recorded stands; an entry
// with none (face down, or one an exchange rebuilt from its data) is judged
// as it stands on the battlefield.
//
// Caller must hold g.mu (write).
func (g *Game) entryRefusesCounterLocked(ev *ReplacementEvent, entered uuid.UUID, kind string) bool {
	if ev == nil {
		return false
	}
	var la entryLookAhead
	switch {
	case entered == uuid.Nil:
		la = g.entryLookAheadLocked(ev)
	case ev.lookAhead != nil:
		la = ev.lookAhead.result
	default:
		return g.cantHaveCounterKindLocked(findBattlefieldCard(g, entered), kind)
	}
	return la.noCounters || (kind == CounterPlusOne && la.noPlusOne) || (kind == CounterMinusOne && la.noMinusOne)
}

// EntryCantHaveCounterForEffect is entryRefusesCounterLocked for an entry
// replacement's own condition (tribute). Caller must hold g.mu (write).
func (g *Game) EntryCantHaveCounterForEffect(ev *ReplacementEvent, kind string) bool {
	return g.entryRefusesCounterLocked(ev, uuid.Nil, kind)
}

// CantHaveCountersForEffect is cantHaveCountersLocked by instance ID, for
// the view and the catalog. Caller must hold g.mu (read is enough).
func (g *Game) CantHaveCountersForEffect(cardID uuid.UUID) bool {
	return g.cantHaveCountersLocked(findBattlefieldCard(g, cardID))
}

// CanMoveCounterForEffect reports whether a `kind` counter can be moved from
// one permanent onto another as an `as` counter (the same kind but for a card
// that says the moved counter becomes another). CR 122.5: moving a counter is
// removing it from the first and putting it on the second, and if either isn't
// possible no counter is removed from or put onto anything. So it is false
// when `from` holds none or the counter can't be removed (Fear of Sleep
// Paralysis), when `to` can't have that kind put on it (Solemnity,
// Blightbeetle, Melira, Sylvok Outcast), and when either has left the
// battlefield or the two are one permanent. A replacement that changes how
// many counters are put (Hardened Scales, Vizier of Remedies) doesn't make the
// move impossible. Caller must hold g.mu (write).
func (g *Game) CanMoveCounterForEffect(from, to uuid.UUID, kind, as string) bool {
	g.freshForEffectLocked()
	src, dst := findBattlefieldCard(g, from), findBattlefieldCard(g, to)
	return from != to && src != nil && dst != nil && src.Counters[kind] > 0 &&
		g.effectReachesLocked(from) && g.effectReachesLocked(to) &&
		!g.counterRemovalLockedLocked(src, kind) && !g.cantHaveCounterKindLocked(dst, as)
}
