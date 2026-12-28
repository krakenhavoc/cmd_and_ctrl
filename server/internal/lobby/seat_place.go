package lobby

// seat_place.go: which place a seat takes at an unstarted table (#9353).
//
// At a Two-Headed Giant or an Emperor table the seat number is the team,
// and at an Emperor table the role too (ADR 0248 §2, ADR 0250 §2). So at
// those tables a seat keeps its number when another one is freed, the
// open place stays where it was, and the next to sit down takes it. Every
// other table closes up, as it always has.
//
// The gaps are the lobby's alone: SeatInfo.Seat and the seats row hold
// the place. The engine's seats stay a list without gaps, in the same
// order. A team table starts only when it is full, and then the two
// numberings are the same.

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// anyPlace asks for no place in particular.
const anyPlace = -1

// keepsPlacesLocked reports whether entry's seat numbers are teams.
func keepsPlacesLocked(entry *gameEntry) bool {
	s := entry.room.Game.TableSettingsSnapshot()
	return s.TwoHeadedGiant || s.Emperor
}

// closeGapsLocked numbers an unstarted table's seats from 0 without gaps,
// unless the table keeps its places and each of them is still at the
// table: the host may have turned the option off, or changed it. Callers
// hold l.mu, and persist the seats when it reports a change.
func closeGapsLocked(entry *gameEntry) bool {
	if entry.room.Game.CurrentState() != game.StateLobby {
		return false
	}
	seats := entry.meta.Players
	limit := entry.room.Game.SeatCap()
	if keepsPlacesLocked(entry) && !slices.ContainsFunc(seats, func(s SeatInfo) bool { return s.Seat >= limit }) {
		return false
	}
	changed := false
	for i := range seats {
		changed = changed || seats[i].Seat != i
		seats[i].Seat = i
	}
	return changed
}

// takePlaceLocked gives p, just added to the engine as its last seat, a
// place at the table, moves it there in the engine's order, and returns
// the place. At a table that keeps its places that is want when it is
// open, otherwise the first open one, leaving a place somebody asked to
// the rematch may still come back to until last. Callers hold l.mu and
// run it inside the applyLocked that added p; seatPlayerLocked then lists
// the seat.
func (l *Lobby) takePlaceLocked(entry *gameEntry, p *game.Player, want int) (int, error) {
	closeGapsLocked(entry)
	if !keepsPlacesLocked(entry) {
		return p.Seat, nil
	}
	limit := entry.room.Game.SeatCap()
	open := make([]int, 0, limit)
	for i := range limit {
		if !slices.ContainsFunc(entry.meta.Players, func(s SeatInfo) bool { return s.Seat == i }) {
			open = append(open, i)
		}
	}
	place := p.Seat
	switch awaited := l.awaitedPlacesLocked(entry); {
	case slices.Contains(open, want):
		place = want
	case len(open) > 0:
		place = open[0]
		if i := slices.IndexFunc(open, func(o int) bool { return !awaited[o] }); i >= 0 {
			place = open[i]
		}
	}
	// Past each seat with a higher place, from the last one down.
	for i := len(entry.meta.Players) - 1; i >= 0 && entry.meta.Players[i].Seat > place; i-- {
		if err := entry.room.Game.SwapSeats(p.ID, entry.meta.Players[i].PlayerID); err != nil {
			return 0, err
		}
	}
	return place, nil
}

// seatPlayerLocked adds seat to the lobby's list, kept in seat order.
// Callers hold l.mu.
func seatPlayerLocked(entry *gameEntry, seat SeatInfo) {
	entry.meta.Players = append(entry.meta.Players, seat)
	sortSeats(entry.meta.Players)
}

// unseatPlayerLocked drops the seat at index idx of the lobby's list and
// closes the gap at a table that doesn't keep its places. Callers hold
// l.mu.
func unseatPlayerLocked(entry *gameEntry, idx int) {
	entry.meta.Players = append(entry.meta.Players[:idx], entry.meta.Players[idx+1:]...)
	closeGapsLocked(entry)
}

// awaitedPlacesLocked is, at a rematch's new table, the places of the
// people who may still accept, by their seat at the old one. Empty at any
// other table, and once the old one is gone. Callers hold l.mu.
func (l *Lobby) awaitedPlacesLocked(entry *gameEntry) map[int]bool {
	old := l.games[entry.rematchOf]
	if entry.rematchOf == uuid.Nil || old == nil || old.rematch == nil {
		return nil
	}
	o, out := old.rematch, map[int]bool{}
	for _, s := range old.meta.Players {
		at, accepted := o.accepted[s.PlayerID]
		seating := accepted && at == uuid.Nil
		undecided := o.open && !accepted && !o.declined[s.PlayerID] && humanAsked(s, o.host)
		if seating || undecided {
			out[s.Seat] = true
		}
	}
	return out
}
