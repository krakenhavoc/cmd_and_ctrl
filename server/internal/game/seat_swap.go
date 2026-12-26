package game

import "github.com/google/uuid"

// seat_swap.go: two lobby seats change places (#8521, ADR 0248).
//
// A Two-Headed Giant table's teams come from the seat: the first two
// seats are one team and the last two the other, so a team is chosen
// by where a player sits (CR 810.3: "Each team decides the order in
// which its players sit"). Seats compact when one is freed, so with
// three seated the first team is always the full one, and a swap is
// the one move that is always possible. A swap inside a team changes
// which of the two is listed first.
//
// It is a lobby move only: once the game has started a seat is
// permanent, as it is for RemovePlayer.

// SwapSeats exchanges the seats of players a and b. Swapping a player
// with themselves changes nothing. ErrGameNotInLobby after Start,
// ErrPlayerNotFound when either is not seated.
func (g *Game) SwapSeats(a, b uuid.UUID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateLobby {
		return ErrGameNotInLobby
	}
	ia, ib := -1, -1
	for i, p := range g.Seats {
		if p == nil {
			continue
		}
		if p.ID == a {
			ia = i
		}
		if p.ID == b {
			ib = i
		}
	}
	if ia < 0 || ib < 0 {
		return ErrPlayerNotFound
	}
	if ia == ib {
		return nil
	}
	g.Seats[ia], g.Seats[ib] = g.Seats[ib], g.Seats[ia]
	g.renumberLobbySeatsLocked()
	return nil
}
