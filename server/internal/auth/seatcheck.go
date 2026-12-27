package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// SeatRemovedMessage is the 401 body message a request carries when its
// session's seat was removed from the table (#2785). The client matches
// on this exact string to tell a removed player from an expired
// session, so it is a constant and not prose.
const SeatRemovedMessage = "removed from table"

// SeatChecker answers one question for WithSeatCheck: has the seat a
// player session names been taken away from its holder?
//
// It is consulted on every Validate, so an implementation must answer
// from memory. lobby.Lobby is the production one.
type SeatChecker interface {
	// SeatRemoved reports whether a player session bound to
	// (gameID, playerID) is for a seat that is no longer at that
	// table. It must say false for a game it does not know, so a
	// table that is not loaded never turns into a sign-out.
	SeatRemoved(gameID, playerID uuid.UUID) bool
}

// SpectatorChecker is the optional second question: has the table taken
// away the spectator session (gameID, spectatorID)? A SeatChecker that
// also implements it has WithSeatCheck refuse a removed spectator the
// way it refuses a removed seat (#3113). Same rules: answer from memory,
// and say false for a game it does not know.
type SpectatorChecker interface {
	SpectatorRemoved(gameID, spectatorID uuid.UUID) bool
}

// WithSeatCheck wraps inner so that Validate also refuses a RolePlayer
// session whose seat has been removed from its table, with
// ErrSeatRemoved (#2785).
//
// Why this is its own wrapper and not Revoke: a session is signed, not
// stored (ADR 0044 decision 3), so Revoke is advisory and the token
// stays good until it expires. Per-user revocation (WithRevocation)
// would sign the person out of every table, and a guest or an agent
// seat has no user to revoke. The seat is the thing that went away, so
// the seat is what is checked. It needs no list of its own: the lobby's
// seat list is the truth, it survives a restart because the seats do,
// and a removed seat that is later re-created gets a new player id, so
// an old token can never match it. A seat removed from a STARTED game
// (#3093) stays in the list, so the engine's Player.Removed flag, carried
// by the snapshot, is what answers instead.
//
// A spectator session (Principal.SpectatorID) is refused the same way
// when seats also implements SpectatorChecker: it names no seat, but the
// table can still have removed it. Everything else passes straight
// through: admin and identified sessions name no seat.
func WithSeatCheck(inner Authenticator, seats SeatChecker) Authenticator {
	if seats == nil {
		return inner
	}
	return &seatCheckAuthenticator{inner: inner, seats: seats}
}

type seatCheckAuthenticator struct {
	inner Authenticator
	seats SeatChecker
}

func (a *seatCheckAuthenticator) Issue(ctx context.Context, p Principal, ttl time.Duration) (string, Principal, error) {
	return a.inner.Issue(ctx, p, ttl)
}

func (a *seatCheckAuthenticator) IssueUntil(ctx context.Context, p Principal, expiresAt time.Time) (string, Principal, error) {
	return a.inner.IssueUntil(ctx, p, expiresAt)
}

func (a *seatCheckAuthenticator) Validate(ctx context.Context, credential string) (Principal, error) {
	p, err := a.inner.Validate(ctx, credential)
	if err != nil {
		return Principal{}, err
	}
	if a.removed(p) {
		return Principal{}, ErrSeatRemoved
	}
	return p, nil
}

// removed reports whether the seat or spectator session p names has been
// taken away by its table.
func (a *seatCheckAuthenticator) removed(p Principal) bool {
	if p.Role == RolePlayer && p.GameID != uuid.Nil && p.PlayerID != uuid.Nil &&
		a.seats.SeatRemoved(p.GameID, p.PlayerID) {
		return true
	}
	if p.Role == RoleSpectator && p.GameID != uuid.Nil && p.SpectatorID != uuid.Nil {
		if sc, ok := a.seats.(SpectatorChecker); ok && sc.SpectatorRemoved(p.GameID, p.SpectatorID) {
			return true
		}
	}
	return false
}

// RemovedSeatSession returns the principal behind a credential that a
// refuses with ErrSeatRemoved and nothing else: it is genuine, unexpired
// and unrevoked, and only its seat (or its spectator place) is gone. ok
// is false for every other credential, a good one included, and for an
// authenticator that WithSeatCheck did not wrap.
//
// It exists so that being removed from a table does not end a person's
// sign-in (#8859). A caller must never act on the seat the principal
// names; what is still true about it is who it belongs to.
func RemovedSeatSession(ctx context.Context, a Authenticator, credential string) (p Principal, ok bool) {
	sc, wrapped := a.(*seatCheckAuthenticator)
	if !wrapped || credential == "" {
		return Principal{}, false
	}
	p, err := sc.inner.Validate(ctx, credential)
	if err != nil || !sc.removed(p) {
		return Principal{}, false
	}
	return p, true
}

func (a *seatCheckAuthenticator) Revoke(ctx context.Context, credential string) error {
	return a.inner.Revoke(ctx, credential)
}

var _ Authenticator = (*seatCheckAuthenticator)(nil)
