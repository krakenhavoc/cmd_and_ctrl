package game

import "github.com/google/uuid"

// library_top_permission.go — S82 (#5458), ADR 0066's 2026-11-30
// amendment: a stored library permission that lasts "for as long as that
// card remains on top of your library" (CastPermission.EndsOffLibraryTop)
// and the public reveal that rides it (CastPermission.RevealsLibraryTop).
//
// Temporal Aperture prints both:
//
//	"Until end of turn, for as long as that card remains on top of your
//	 library, play with the top card of your library revealed and you may
//	 play that card without paying its mana cost."
//
// The permission names the card object (ScopeCards, TopOfLibraryOnly),
// so a card that leaves the library is a new object and is not opened
// (CR 400.7). What the epoch cannot see is the card staying in the
// library while it stops being on top: something put on top of it, a
// scry that sends it to the bottom, a shuffle. CR 611.2b says a "for as
// long as" duration that has ended does not begin again, so the
// permission has to be dropped at the moment it ends, not merely be
// dormant while the card is covered.

// namedCardOnLibraryTopLocked reports whether the card a library
// permission names is, as the very object it named, the top card of the
// library the permission is over.
//
// Caller must hold g.mu.
func (g *Game) namedCardOnLibraryTopLocked(p *CastPermission) bool {
	if p == nil || p.Zone != ZoneLibrary || len(p.Cards) == 0 {
		return false
	}
	owner := g.playerByIDLocked(p.PileOwnerFor(p.Player))
	if owner == nil || owner.Library == nil || len(owner.Library.Cards) == 0 {
		return false
	}
	return p.NamesCard(owner.Library.Cards[len(owner.Library.Cards)-1])
}

// lapseOffTopLibraryPermissionsLocked drops every stored
// EndsOffLibraryTop permission whose card is no longer on top of its
// library. shuffled names a library that has just been shuffled: every
// such permission over it ends, wherever the card landed (CR 701.24a).
// uuid.Nil shuffled nothing.
//
// Called from EmitEvent (every move, draw, scry and shuffle announces
// itself), from the state checks and from shuffleLibraryLocked. A no-op,
// and allocation-free, in every game no such permission is held in.
// Allocates a fresh slice when it drops one, for the reason
// sweepCastPermissionsLocked gives: the backing array is shared with the
// undo snapshots.
//
// Caller must hold g.mu (write).
func (g *Game) lapseOffTopLibraryPermissionsLocked(shuffled uuid.UUID) {
	for _, p := range g.Seats {
		if p == nil || len(p.CastPermissions) == 0 {
			continue
		}
		drop := -1
		for i := range p.CastPermissions {
			if g.offTopPermissionEndedLocked(&p.CastPermissions[i], shuffled) {
				drop = i
				break
			}
		}
		if drop < 0 {
			continue
		}
		kept := make([]CastPermission, 0, len(p.CastPermissions)-1)
		for i := range p.CastPermissions {
			if i == drop || g.offTopPermissionEndedLocked(&p.CastPermissions[i], shuffled) {
				continue
			}
			kept = append(kept, p.CastPermissions[i])
		}
		if len(kept) == 0 {
			kept = nil
		}
		p.CastPermissions = kept
	}
}

// offTopPermissionEndedLocked is lapseOffTopLibraryPermissionsLocked's
// test for one permission.
func (g *Game) offTopPermissionEndedLocked(perm *CastPermission, shuffled uuid.UUID) bool {
	if !perm.EndsOffLibraryTop {
		return false
	}
	if shuffled != uuid.Nil && perm.PileOwnerFor(perm.Player) == shuffled {
		return true
	}
	return !g.namedCardOnLibraryTopLocked(perm)
}

// libraryTopRevealedByPermissionLocked reports whether playerID holds a
// live stored permission that reveals the top card of their own library
// (CastPermission.RevealsLibraryTop). Liveness is the one test,
// CastPermissionActiveForEffect, so the reveal ends exactly when the
// permission does.
//
// Caller must hold g.mu.
func (g *Game) libraryTopRevealedByPermissionLocked(playerID uuid.UUID) bool {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return false
	}
	for i := range p.CastPermissions {
		perm := &p.CastPermissions[i]
		if !perm.RevealsLibraryTop || perm.Zone != ZoneLibrary || perm.PileOwnerFor(playerID) != playerID {
			continue
		}
		if g.CastPermissionActiveForEffect(perm, playerID) {
			return true
		}
	}
	return false
}
