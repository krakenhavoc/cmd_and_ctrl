package game

import (
	"slices"

	"github.com/google/uuid"
)

// control_effects.go is gain-and-exchange of control from a spell or
// an ability (CR 613.1b, CR 701.12; ADR 0063, #756).
//
// Before S38 the only way into the layer-2 control bucket was an
// Aura's static ability (`ControlAttachedBySource`, Mind Control).
// Everything the bucket needed was already there:
//
//   - `Card.BaseController`, captured on the first recompute after a
//     permanent enters (layers.go) and cleared by `MoveCard`, is the
//     value the printed characteristic reseeds from every pass. So
//     control REVERTS by itself when an effect stops applying, and
//     nothing has to remember who had it.
//   - The per-bucket timestamp sort is CR 613.7: an Act of Treason
//     resolved after a Mind Control wins because it is later, and
//     when it expires the Mind Control is applying again.
//   - `materialiseControlLocked` writes layer 2's answer back onto
//     `Card.Controller` and carries the two consequences with it —
//     summoning sickness under the new controller (CR 302.6) and
//     removal from combat (CR 506.4).
//
// So a gain of control is not a new mechanism. It is one continuous
// effect in the layer-2 bucket with a `Duration` on it, and the whole
// of this file is the two ways a spell can ask for one.
//
// Since ADR 0041 phase 3 (#1497) that effect is a `ScopedEffect`, a
// data record with one `setController` mod (scoped_effects.go), not
// a closure-bearing `ScopedStatic`. An Agent of Treachery's theft
// lasts the rest of the game, and as a closure it kept the table off
// the restore path for all of it.

// GainControlForEffect registers a layer-2 continuous effect handing
// control of `target` to `controller` for `d` (CR 613.1b).
//
// Returns false, having registered nothing, when `target` is not on
// the battlefield (there is no object to change the control of) or
// `controller` has left the game (CR 800.4b: the change doesn't happen).
//
// The effect is PINNED to the target as it is now — instance ID plus
// battlefield-entry stamp. That is CR 611.2c (the affected set is
// locked in when the effect starts) and CR 400.7 (a permanent that
// leaves and returns is a new object), and it is what makes a stolen
// creature flickered in response come back to its owner. It is also
// the registry's garbage collection: an indefinite theft stops
// existing the moment the stolen permanent does.
//
// `sourceID` is the spell or ability that created the effect, stored
// as last-known information for logs and for `source`-reading
// predicates. `controller` is an arbitrary player, so "target
// opponent gains control" is the same call with a different argument
// — what those cards still wait on is the choose-a-player prompt,
// not this primitive.
//
// Caller must hold g.mu (write). Effects call this from inside the
// resolution frame, which already holds it.
func (g *Game) GainControlForEffect(sourceID, target, controller uuid.UUID, d Duration, label string) bool {
	if controller == uuid.Nil {
		return false
	}
	c, ok := g.battlefieldCardLocked(target)
	if !ok {
		return false
	}
	// #6203: "other players can't gain control of" (Guardian Beast).
	if othersCantGainControlLocked(c, controller) {
		return false
	}
	return g.RegisterScopedEffectForEffect(sourceID, g.PinnedObjectsLocked(target),
		[]Mod{SetControllerMod(controller)}, g.PinnedTo(d, target), label)
}

// ExchangeControlForEffect exchanges control of two permanents
// (CR 701.12), as Switcheroo does.
//
// ALL OR NOTHING (CR 701.12a): both objects are checked before
// either effect is registered, and if either has left the
// battlefield no control is exchanged at all — the function returns
// false having changed nothing. Two permanents controlled by the same
// player are not exchanged either (CR 701.12b).
//
// ONE EFFECT, ONE TIMESTAMP (CR 613.7). The two halves are two
// entries in the registry because they apply to two different
// objects, but they share a single timestamp, so a later
// control-changer beats both of them or neither. Two clock reads
// would make the exchange something a well-timed third effect could
// split in half.
//
// Each half is `Indefinite` (CR 611.2a — an exchange states no
// duration) and pinned to its own object. If one of the two later
// leaves the battlefield, that half stops applying and the other
// stands: the exchange already happened.
//
// Caller must hold g.mu (write).
func (g *Game) ExchangeControlForEffect(sourceID, a, b uuid.UUID, label string) bool {
	if a == uuid.Nil || b == uuid.Nil || a == b {
		return false
	}
	ca, okA := g.battlefieldCardLocked(a)
	cb, okB := g.battlefieldCardLocked(b)
	if !okA || !okB {
		return false
	}
	aTo, bTo := cb.Controller, ca.Controller
	if aTo == uuid.Nil || bTo == uuid.Nil {
		return false
	}
	// CR 701.12b: two permanents one player controls exchange nothing.
	// Registering "you control this" twice would not be nothing: it would
	// outlast the Act of Treason that lent the player one of them.
	if aTo == bTo {
		return false
	}
	// #6203, CR 701.12b: a half that can't happen means no exchange.
	if othersCantGainControlLocked(ca, aTo) || othersCantGainControlLocked(cb, bTo) {
		return false
	}
	ts := timeNowUnixNano()
	g.registerScopedEffectLocked(sourceID, g.PinnedObjectsLocked(a), []Mod{SetControllerMod(aTo)},
		g.PinnedTo(IndefiniteDuration(), a), label, ts)
	g.registerScopedEffectLocked(sourceID, g.PinnedObjectsLocked(b), []Mod{SetControllerMod(bTo)},
		g.PinnedTo(IndefiniteDuration(), b), label, ts)
	return true
}

// ControlIsSettledForEffect reports whether `player` controls the
// permanent `id` and nothing already in force could hand it to anyone
// else as another effect ends: either no effect says who controls it and
// `player` is its default controller, or the effect that does (the latest
// one, CR 613.7) gives it to `player` with no end.
//
// It is what "gain control of all …" asks before it registers anything.
// A permanent `player` controls only until end of turn is NOT settled:
// their new, unending effect has to be there when the borrowing ends. One
// that nobody ever took is, and needs no effect at all.
//
// Caller must hold g.mu (write).
func (g *Game) ControlIsSettledForEffect(id, player uuid.UUID) bool {
	g.RecomputeLayersIfStaleLocked()
	c, ok := g.battlefieldCardLocked(id)
	if !ok || c.Controller != player {
		return false
	}
	var last *ScopedEffect
	var to uuid.UUID
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if last != nil && e.Timestamp < last.Timestamp {
			continue
		}
		if !slices.ContainsFunc(e.Affected, func(a AffectedObject) bool { return memberMatches(a, c) }) {
			continue
		}
		for _, m := range e.Mods {
			if m.Kind == ModSetController {
				last, to = e, m.Player
			}
		}
	}
	ch := c.Effective()
	if last == nil {
		// A static (Control Magic on your own creature) names itself.
		return ch.ControlSource == uuid.Nil && ch.ControlEffectController == uuid.Nil &&
			(c.BaseController == uuid.Nil || c.BaseController == player)
	}
	return to == player && last.Duration.Kind == Indefinite && ch.ControlSource == last.Source.ID
}

// controlChange is one permanent's layer-2 control delta, collected
// by materialiseControlLocked and emitted by the recompute once the
// pass has finished. Values only — the battlefield slice the walk
// read them off may be reallocated by the time they are emitted.
type controlChange struct {
	card   uuid.UUID
	from   uuid.UUID
	to     uuid.UUID
	source uuid.UUID
	// effectController is who controlled the effect that took it (the
	// donor, for a gift), read from Characteristic.ControlEffectController.
	effectController uuid.UUID
}

// emitControlChangesLocked emits one EventControlChanged per delta
// the materialise step found (#930, CR 613.1b).
//
// ONE event and ONE emission point, for the reason
// materialiseControlLocked is one step: every way control can move —
// an Aura's static, a spell's scoped static, an exchange, a duration
// expiring, the Mind Control being destroyed — is a layer-2 delta and
// arrives here. A gain emitted from GainControlForEffect would have
// missed all four of the others.
//
// Nothing here opens an event batch, so the whole pass is one
// occurrence: CR 701.12's exchange is two events with one Batch, and
// a "whenever one or more" ability guarded by OncePerBatch fires once
// for it (#829, CR 603.2c).
//
// The order is battlefield order, which is deterministic and what a
// replay reproduces.
//
// Caller must hold g.mu in write mode.
func (g *Game) emitControlChangesLocked(changed []controlChange) {
	for _, ch := range changed {
		// #5685, ADR 0188 Decision 14: a creature named by a rule that is
		// waiting for its combat is dropped from it when its controller
		// changes, even if the first controller has it back by then.
		g.dropPhaseEffectMemberLocked(ch.card)
		g.EmitEvent(Event{
			Kind:             EventControlChanged,
			Actor:            ch.to,
			Target:           ch.from,
			CardID:           ch.card,
			Source:           ch.source,
			EffectController: ch.effectController,
		})
	}
}

// removeFromCombatLocked takes one permanent out of combat
// (CR 506.4): its declaration AND the announcement bookkeeping that
// describes the declaration.
//
// The announcements are the part that was missing. `announcedAttacks`
// (#830/#859) records that a creature has had its one `EventAttack`
// for this combat, and `announcedBlocks` / `blockedAttackers` do the
// same for blocks. Clearing `AttackingTarget` without clearing
// them left a creature that a control change pulled out of combat
// marked as already-announced, so if it was declared as an attacker
// again in the same combat — under its new controller, after a second
// declare-attackers step, or after the control effect ended — it
// would fire no "whenever ~ attacks" trigger. `clearCombatLocked`
// clears both together for the whole board at end of combat; this is
// the same pairing for one permanent.
//
// Caller must hold g.mu.
func (g *Game) removeFromCombatLocked(c *Card) {
	if c == nil {
		return
	}
	// #1218: only when this permanent was actually ATTACKING — a
	// blocker pulled out of combat never was, and bumping for it would
	// pay for a recompute nothing needs. See
	// invalidateLayersForAttackChangeLocked.
	if c.AttackingTarget != uuid.Nil {
		g.invalidateLayersForAttackChangeLocked()
	}
	c.AttackingTarget = uuid.Nil
	c.ExertOnAttack = false
	c.EnlistOnAttack = uuid.Nil
	c.clearBlocking()
	delete(g.announcedAttacks, c.InstanceID)
	g.forgetAttackDefenderLocked(c.InstanceID)
	// CR 702.22f: an attacker removed from combat leaves its band.
	g.leaveBandLocked(c.InstanceID)
	delete(g.announcedBlocks, c.InstanceID)
	// Its own blocked state only: an attacker removed from combat is
	// no longer blocked because it is no longer in combat at all
	// (CR 506.4). Taking a BLOCKER out of combat leaves the attacker
	// it was blocking blocked, which is CR 509.1h and the whole point
	// of #715 — that row is keyed by the attacker and is not touched
	// here.
	delete(g.blockedAttackers, c.InstanceID)
}
