package lobby

// panic.go is the lobby's half of ADR 0244 (#7507): closing a table the
// room layer gave up on, keeping one table's panic out of the sweeps and
// watchers that serve every table, and letting a quarantined table back.

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// panicRetryWait is how long a watcher waits before it starts again
// after a panic. A var only for tests.
var panicRetryWait = time.Second

// panicEvictor is a GameEvictor that can tell the players why. *ws.Hub
// is one.
type panicEvictor interface {
	EvictAfterPanic(gameID uuid.UUID) int
}

// dropAfterPanic takes a table the room manager closed after a panic
// out of the lobby: its entry goes, its bots stop and its sockets close.
// Its rows are not written, so the table still reads as unfinished, and
// a restart or a hot restore pairs them with its restore point again. It
// is the registered ws.RoomManager.SetPanicCloseHandler, and runs on a
// goroutine that holds nothing.
func (l *Lobby) dropAfterPanic(id uuid.UUID, room *ws.Room) {
	l.mu.Lock()
	entry := l.games[id]
	if entry != nil && entry.room != room {
		entry = nil
	}
	bots, evictor := l.bots, l.evictor
	l.mu.Unlock()

	if entry != nil {
		// A draft waits for this match: it is told the match has no
		// winner, as for one nobody finished. Before the entry goes,
		// while the report can still find the draft.
		contain.Do(nil, metrics.PanicLobby, func() { l.reportDraftMatch(entry, true) }, "game_id", id)
		l.dropPanicked(id, entry)
	}
	if evictor != nil {
		if pe, ok := evictor.(panicEvictor); ok {
			pe.EvictAfterPanic(id)
		} else {
			evictor.EvictGame(id)
		}
	}
	if bots != nil {
		bots.StopBots(id)
	}
}

func (l *Lobby) dropPanicked(id uuid.UUID, entry *gameEntry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.games[id] != entry {
		return
	}
	l.dropEntryLocked(id)
	l.dropReclaimsLocked(id)
}

// watchContained runs one of a table's watchers, starting it again after
// a panic until the table is closed for them or leaves the lobby. The
// watchers read the table's state afresh when they start, so nothing is
// missed.
func (l *Lobby) watchContained(entry *gameEntry, watch func()) {
	for {
		panicked, closed := entry.room.Contain(nil, metrics.PanicLobby, watch)
		if !panicked || closed {
			return
		}
		select {
		case <-entry.stop:
			return
		case <-time.After(panicRetryWait):
		}
	}
}

// adoptContained is adoptRestored with a panic contained to the table:
// it is closed again, its files and rows kept.
func (l *Lobby) adoptContained(log *slog.Logger, o ws.RestoreOutcome) (adopted, panicked bool) {
	panicked = contain.Do(log, metrics.PanicBoot, func() { adopted = l.adoptRestored(log, o) }, "game_id", o.GameID)
	if panicked {
		o.Room.CloseAfterPanic("bringing the restored table into the lobby panicked")
		return false, true
	}
	return adopted, false
}

// ReleaseQuarantine lets a quarantined table back: it is taken off the
// crash record and the hot restore runs, so the table comes back now if
// the load cap has room and is deferred like any other if not. A table
// that is not quarantined is ErrGameNotFound.
func (l *Lobby) ReleaseQuarantine(log *slog.Logger, id uuid.UUID) (RestoreDeferredResult, error) {
	was, err := l.mgr.ReleaseQuarantine(id)
	if err != nil {
		return RestoreDeferredResult{}, err
	}
	if !was {
		return RestoreDeferredResult{}, ErrGameNotFound
	}
	return l.RestoreDeferred(log), nil
}

// adminReleaseQuarantine is POST /admin/games/{id}/release-quarantine,
// behind requireAdmin. No body; the answer is the hot restore's.
func adminReleaseQuarantine(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	res, err := c.Lobby.ReleaseQuarantine(c.logger(), id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, res)
}
