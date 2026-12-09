package game

import (
	"errors"

	"github.com/google/uuid"
)

// cant_become_tapped.go — S82 seam S11-06: "<those creatures> can't become
// tapped unless they're being declared as attackers" (Ood Sphere's Red-Eye
// ability, until your next turn).
//
// THE RULE. An effect that says a permanent can't become tapped stops every
// tap of it: a cost that would tap it can't be paid (CR 118.3: a player
// can't pay a cost without the resources to pay it fully), so neither its
// own {T} ability, its mana abilities, convoke, crew, improvise, waterbend
// nor any "tap an untapped creature you control" cost can use it, and an
// effect that would tap it does nothing to it. The one exception the card
// prints is the attack: CR 508.1f's "attacking simply causes creatures to
// become tapped" still taps it as it is declared. Entering the battlefield
// tapped (or phasing in tapped) is not becoming tapped.
//
// THE SHAPE. ModCantBecomeTapped, a rules gate (readerRule) on a ScopeGame
// record with the effect's duration: Objects are the permanents it holds,
// each pinned to the object it was (CR 400.7), so a creature that left and
// came back is free. CantBecomeTappedLocked is the one predicate every tap
// site reads.

// ModCantBecomeTapped is "<Objects> can't become tapped unless they're
// being declared as attackers". Scope ScopeGame.
const ModCantBecomeTapped ModKind = "cantBecomeTapped"

// ErrCantBecomeTapped is the refusal of a payment that would tap a
// permanent that can't become tapped. It wraps ErrAlreadyTapped, so a
// caller that tells "can't tap this" apart from everything else still does.
var ErrCantBecomeTapped = errors.Join(ErrAlreadyTapped, errors.New("that permanent can't become tapped"))

// CantBecomeTappedForEffect records that each permanent in `ids` can't
// become tapped (except by attacking) for duration `d`. Permanents not on
// the battlefield are skipped; nothing is written when none is left.
// Reports whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) CantBecomeTappedForEffect(sourceID, controller uuid.UUID, ids []uuid.UUID, d Duration, label string) bool {
	var objs []ObjectRef
	for _, id := range ids {
		if c := findBattlefieldCard(g, id); c != nil {
			objs = append(objs, ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch})
		}
	}
	if len(objs) == 0 {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, controller, []Mod{{Kind: ModCantBecomeTapped, Objects: objs}}, d, label)
}

// cantBecomeTappedModProblem is registration's and restore's check: at
// least one named permanent, none of them nil.
func cantBecomeTappedModProblem(m Mod) string {
	if len(m.Objects) == 0 {
		return "a cantBecomeTapped record names no permanent"
	}
	for _, o := range m.Objects {
		if o.ID == uuid.Nil {
			return "a cantBecomeTapped record names a nil permanent"
		}
	}
	return ""
}

// CantBecomeTappedLocked reports whether a live ModCantBecomeTapped record
// holds `c`, the same object it named.
//
// Caller must hold g.mu (read is enough).
func (g *Game) CantBecomeTappedLocked(c *Card) bool {
	if c == nil || len(g.ScopedEffects) == 0 {
		return false
	}
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if !scopedEffectHasMod(e, ModCantBecomeTapped) || g.durationExpiredLocked(e.Duration, false) {
			continue
		}
		for _, m := range e.Mods {
			if m.Kind != ModCantBecomeTapped {
				continue
			}
			for _, o := range m.Objects {
				if o.ID == c.InstanceID && o.Epoch == c.ObjectEpoch {
					return true
				}
			}
		}
	}
	return false
}

// CantBecomeTappedByIDLocked is CantBecomeTappedLocked by ID, for the effects
// package and the view: false for a card not on the battlefield.
//
// Caller must hold g.mu (read is enough).
func (g *Game) CantBecomeTappedByIDLocked(id uuid.UUID) bool {
	return g.CantBecomeTappedLocked(findBattlefieldCard(g, id))
}

// tappableLocked is "an untapped permanent that can become tapped": what a
// cost that taps it asks of it.
//
// Caller must hold g.mu.
func (g *Game) tappableLocked(c *Card) bool {
	return c != nil && !c.Tapped && !g.CantBecomeTappedLocked(c)
}

// refuseCantBecomeTappedLocked is the payment gate: ErrCantBecomeTapped
// when any permanent a cost would tap can't become tapped.
//
// Caller must hold g.mu.
func (g *Game) refuseCantBecomeTappedLocked(lists ...[]uuid.UUID) error {
	if len(g.ScopedEffects) == 0 {
		return nil
	}
	for _, ids := range lists {
		for _, id := range ids {
			if g.CantBecomeTappedByIDLocked(id) {
				return ErrCantBecomeTapped
			}
		}
	}
	return nil
}
