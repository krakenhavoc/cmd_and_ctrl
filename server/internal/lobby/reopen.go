package lobby

// reopen.go: a game that comes back from its end. The admin can undo
// past the end of a game (ADR 0057), and a bot runner exits the moment
// its game ends, so the lobby starts the table's bots again.

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// restartBotsAfterReopen starts the runners of a reopened table's bot
// seats and stand-ins, the same ones an unarchive starts. A runner still
// winding down from the end is stopped and waited for first
// (aiseat.Manager), so no seat gets two. An archived table starts none:
// unarchiving it will.
//
// It is the registered ws.RoomManager.SetReopenHandler, and runs on a
// goroutine that holds nothing. The bot host is called without l.mu,
// because it waits for runners.
func (l *Lobby) restartBotsAfterReopen(id uuid.UUID, room *ws.Room) {
	l.mu.Lock()
	entry := l.games[id]
	if entry == nil || entry.room != room {
		l.mu.Unlock()
		return
	}
	l.syncStateLocked(entry) // the undone ending is no longer the result
	if entry.meta.Archived() ||
		room.ClosedByPanic() || room.Game.CurrentState() != game.StateActive {
		l.mu.Unlock()
		return
	}
	bots, standIns := l.botStartLocked(entry), l.standInStartLocked(entry)
	host := l.bots
	var stoodIn []uuid.UUID
	for _, s := range entry.meta.Players {
		if s.StandIn != "" {
			stoodIn = append(stoodIn, s.PlayerID)
		}
	}
	l.mu.Unlock()
	if bots == nil && standIns == nil {
		return
	}
	if bots != nil {
		bots()
	}
	if standIns != nil {
		standIns()
	}

	// The table may have been archived or deleted, or a seat taken back,
	// since the check above. Whoever did it stopped the bots before these
	// started, so stop them again.
	l.mu.Lock()
	closed := l.games[id] != entry || entry.meta.Archived()
	var takenBack []uuid.UUID
	for _, seat := range stoodIn {
		if s, ok := findSeat(entry.meta.Players, seat); !ok || s.StandIn == "" {
			takenBack = append(takenBack, seat)
		}
	}
	l.mu.Unlock()
	if closed {
		host.StopBots(id)
		return
	}
	if h, ok := host.(StandInHost); ok {
		for _, seat := range takenBack {
			h.StopStandIn(id, seat)
		}
	}
}
