package lobby

// seat_swap.go: POST /games/{id}/seats/swap, two lobby seats change
// places (#8521, ADR 0248).
//
// A Two-Headed Giant table's teams come from the seat (the first two
// seats are one team, the last two the other), so this is how the host
// puts two players on one team, or a bot beside a person: the bot is
// added to the next free seat and then swapped. The route works at any
// unstarted table; only a Two-Headed Giant table gives seat order a
// meaning beyond who goes first.

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ErrNotSeatArranger is POST /games/{id}/seats/swap's 403: the same
// people who may remove a seat may move one.
var (
	ErrNotSeatArranger = errors.New("lobby: only the table host, its creator or the admin may move a seat")
	// ErrSwapNotSeated is the 422 for a swap naming a player who has no
	// seat at the table.
	ErrSwapNotSeated = errors.New("lobby: both players must be seated at this table")
)

// SwapSeats exchanges the seats of players a and b at an unstarted
// table, in the engine and in the lobby's seat list, and broadcasts the
// change. ErrGameStarted after Start, ErrSwapNotSeated when either is
// not seated here.
func (l *Lobby) SwapSeats(id, a, b uuid.UUID) (GameMeta, error) {
	var broadcast func()
	defer func() {
		if broadcast != nil {
			broadcast()
		}
	}()
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.games[id]
	if !ok {
		return GameMeta{}, ErrGameNotFound
	}
	if entry.room.Game.CurrentState() != game.StateLobby {
		return GameMeta{}, ErrGameStarted
	}
	ia, ib := -1, -1
	for i, seat := range entry.meta.Players {
		if seat.PlayerID == a {
			ia = i
		}
		if seat.PlayerID == b {
			ib = i
		}
	}
	if ia < 0 || ib < 0 {
		return GameMeta{}, ErrSwapNotSeated
	}
	if ia == ib {
		return copyMeta(entry.meta), nil
	}
	var err error
	if broadcast, err = l.applyLocked(id, entry, func() error {
		return entry.room.Game.SwapSeats(a, b)
	}); err != nil {
		switch {
		case errors.Is(err, game.ErrGameNotInLobby):
			return GameMeta{}, ErrGameStarted
		case errors.Is(err, game.ErrPlayerNotFound):
			return GameMeta{}, ErrSwapNotSeated
		}
		return GameMeta{}, err
	}
	ps := entry.meta.Players
	// Each takes the other's place; an open one stays open (seat_place.go).
	ps[ia], ps[ib] = ps[ib], ps[ia]
	ps[ia].Seat, ps[ib].Seat = ps[ib].Seat, ps[ia].Seat
	l.persistSeatsLocked(entry)
	l.touchLocked(entry) // ADR 0211 §1: a seat moving is lobby activity
	return copyMeta(entry.meta), nil
}

// swapSeatsRequest is the body of POST /games/{id}/seats/swap.
type swapSeatsRequest struct {
	A string `json:"a"`
	B string `json:"b"`
}

// swapSeats handles POST /games/{id}/seats/swap.
func swapSeats(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	var body swapSeatsRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	a, errA := uuid.Parse(body.A)
	b, errB := uuid.Parse(body.B)
	if errA != nil || errB != nil {
		return httpError(http.StatusBadRequest, "a and b must be player ids")
	}
	meta, err := c.Lobby.Get(id)
	if err != nil {
		return err
	}
	admin := c.isAdmin(p)
	if !CanRemoveSeat(p, meta, admin) {
		return ErrNotSeatArranger
	}
	meta, err = c.Lobby.SwapSeats(id, a, b)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, redactMetaFor(p, admin, id, meta))
}
