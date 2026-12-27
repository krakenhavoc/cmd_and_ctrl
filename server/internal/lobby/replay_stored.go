package lobby

// replay_stored.go: who may download the replay of a table that is not in
// memory (#9027). A finished table leaves memory (a boot does not bring an
// old one back, and an idle one is let go), but its rows and its replay stay
// until it is deleted, so the rows answer what the room would have.
//
// The rules are downloadReplay's own. Three things it reads from the room or
// gets from the session check have to be found elsewhere:
//
//   - THE GAME ENDED. games.state alone does not say so: a table that could
//     not be restored, or was closed for being idle, is also written "ended"
//     (closeUnresidentRows, unloadIdleLocked). Only a recorded result does,
//     and only if no restore point could still bring the game back unfinished.
//   - THE SEAT IS STILL THEIRS. auth.WithSeatCheck answers only for a table
//     in memory. Here the seat has to be in the seats rows, and must not
//     carry the marker RemoveStartedSeatBlocking leaves.
//   - THE SPECTATOR WAS NOT REMOVED. The same marker, a table_blocks row.

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hasRecordedResult reports whether the row says the game was played to its
// end: a win or a draw. The winner alone is enough, for a game that ended
// before games.outcome existed.
func (g GameRecord) hasRecordedResult() bool {
	return g.State == string(game.StateEnded) && (g.Outcome != "" || g.WinnerSeat != nil)
}

// storedReplay decides downloadReplay for a table that is not in memory. It
// returns the viewer to filter for and the replay's path ("" when the server
// keeps none), or the refusal as an HTTP error.
func (l *Lobby) storedReplay(id uuid.UUID, p auth.Principal, admin bool) (viewerID, path string, err error) {
	notASeat := httpError(http.StatusForbidden, "not a seat in this game")
	l.mu.Lock()
	rec, seats, err := l.loadUnresident(id)
	l.mu.Unlock()
	if errors.Is(err, ErrGameNotFound) && !admin && p.GameID != id {
		return "", "", notASeat
	}
	if err != nil {
		return "", "", err
	}
	path = l.mgr.ReplayPath(id)
	if admin {
		return "", path, nil
	}

	if p.GameID != id {
		seat, ok := seatOfUser(l.metaFromRecords(rec, seats).Players, p.UserID)
		if !ok || seat.IsBot {
			return "", "", notASeat
		}
		viewerID = seat.PlayerID.String()
	} else {
		ok, err := l.storedSessionStands(id, p, seats)
		if err != nil {
			return "", "", err
		}
		if !ok {
			return "", "", notASeat
		}
		viewerID = replayViewerID(p)
	}
	if !rec.hasRecordedResult() || l.mgr.MayComeBackUnfinished(id) {
		return "", "", httpError(http.StatusForbidden, "replay is available once the game has ended")
	}
	return viewerID, path, nil
}

// storedSessionStands is auth.WithSeatCheck for a session bound to a table
// that is not in memory: whether the seat or the spectator place it names is
// one the table still recognises.
func (l *Lobby) storedSessionStands(id uuid.UUID, p auth.Principal, seats []SeatRecord) (bool, error) {
	session := p.SpectatorID
	switch p.Role {
	case auth.RolePlayer:
		session = p.PlayerID
		if _, ok := findSeat(l.metaFromRecords(GameRecord{}, seats).Players, session); !ok {
			return false, nil
		}
	case auth.RoleSpectator:
	default:
		return false, nil
	}
	ctx, cancel := storeCtx()
	defer cancel()
	blocks, err := l.store.Blocks(ctx, id)
	if err != nil {
		return false, err
	}
	for _, b := range blocks {
		if b.Kind == BlockSpectator && b.Subject == session.String() {
			return false, nil
		}
	}
	return true, nil
}
