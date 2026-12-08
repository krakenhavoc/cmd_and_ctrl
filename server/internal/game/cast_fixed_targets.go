package game

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// cast_fixed_targets.go — S82 GAP10 seam S10-16 (#6479): a cast
// permission that fixes the spell's targets.
//
//	Ring Out  "Whenever an opponent casts a spell named Sol Ring, if Ring
//	           Out is in your library, you may search your library for
//	           Ring Out, and cast it without paying its mana cost
//	           targeting that Sol Ring, then shuffle."
//
// The effect names the target, so the caster has no choice to make at CR
// 601.2c: the permission carries it (CastPermission.FixedTargets) and the
// cast it is the reason for announces exactly it. Three readers, one
// predicate (pinnedCastTargetsLocked):
//
//   - the target walk (specMatchesLocked) keeps only the pinned objects
//     for the card while the permission names it, so the view's
//     legal_targets, the legal-move enumerator and the bot offer the one
//     cast the effect allows, and the client's picker needs nothing new;
//   - the cast (castSpellLocked) fills an empty announcement with the
//     pinned targets and refuses any other (applyFixedCastTargetsLocked);
//   - a pinned object that is no longer a legal target falls out of the
//     walk like any other, so the cast has no legal target and cannot be
//     made (CR 601.2c), and the offer's decline is the only answer.
//
// Plain data on a stored permission: no func reachable from Game, and the
// closure census does not move.

// ErrFixedCastTargets refuses a cast under a target-fixing permission that
// announced other targets.
var ErrFixedCastTargets = fmt.Errorf("%w: this cast must target what the effect named", ErrIllegalTarget)

// fixedTargetPermissionLocked is the live permission of `player` that
// names `card` and fixes its targets, or nil.
//
// Caller must hold g.mu.
func (g *Game) fixedTargetPermissionLocked(player uuid.UUID, card *Card) *CastPermission {
	if card == nil {
		return nil
	}
	p := g.playerByIDLocked(player)
	if p == nil {
		return nil
	}
	for i := range p.CastPermissions {
		perm := &p.CastPermissions[i]
		if len(perm.FixedTargets) == 0 || !perm.NamesCard(*card) {
			continue
		}
		if g.CastPermissionActiveForEffect(perm, player) {
			return perm
		}
	}
	return nil
}

// pinnedCastTargetsLocked answers the objects a spell being cast may
// target when a live permission over it fixes them. Only a cast reads it:
// the object is the card in the zone it is cast from, which the
// permission names (CR 400.7 gives the spell a new epoch, so the spell on
// the stack is never pinned).
//
// Caller must hold g.mu.
func (g *Game) pinnedCastTargetsLocked(src TargetSource) ([]uuid.UUID, bool) {
	if !src.casting || src.Object == nil {
		return nil, false
	}
	perm := g.fixedTargetPermissionLocked(src.Controller, src.Object)
	if perm == nil {
		return nil, false
	}
	return perm.FixedTargets, true
}

// keepPinnedTargets is lt narrowed to the pinned objects.
func keepPinnedTargets(lt LegalTargets, pinned []uuid.UUID) LegalTargets {
	var out LegalTargets
	for _, id := range lt.Players {
		if slices.Contains(pinned, id) {
			out.Players = append(out.Players, id)
		}
	}
	for _, id := range lt.Cards {
		if slices.Contains(pinned, id) {
			out.Cards = append(out.Cards, id)
		}
	}
	return out
}

// applyFixedCastTargetsLocked settles a cast's targets under `grant`: an
// empty announcement is given the pinned objects (each as the ref the
// walk would make, slot by position), and any other must name exactly
// them. A grant that pins nothing leaves params alone.
//
// Caller must hold g.mu.
func (g *Game) applyFixedCastTargetsLocked(grant *CastPermission, params CastSpellParams) (CastSpellParams, error) {
	if grant == nil || len(grant.FixedTargets) == 0 {
		return params, nil
	}
	if len(params.Targets) == 0 {
		refs := make([]TargetRef, 0, len(grant.FixedTargets))
		for slot, id := range grant.FixedTargets {
			refs = append(refs, g.fixedTargetRefLocked(id, slot))
		}
		params.Targets = refs
		return params, nil
	}
	if len(params.Targets) != len(grant.FixedTargets) {
		return params, ErrFixedCastTargets
	}
	for i, ref := range params.Targets {
		if ref.ID != grant.FixedTargets[i] {
			return params, ErrFixedCastTargets
		}
	}
	return params, nil
}

// fixedTargetRefLocked is the announce-time ref for a pinned object: a
// player when it names a seat, a card otherwise.
//
// Caller must hold g.mu.
func (g *Game) fixedTargetRefLocked(id uuid.UUID, slot int) TargetRef {
	if g.playerByIDLocked(id) != nil {
		return TargetRef{Kind: TargetPlayer, ID: id, Slot: slot}
	}
	return TargetRef{Kind: TargetCard, ID: id, Slot: slot}
}
