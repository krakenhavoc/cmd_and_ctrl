package ws

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
)

// SetReopenHandler sets what runs when an ended game is back in play:
// the admin undid past its end (ADR 0057). Whatever stopped when the
// game ended, the table's bot runners above all, starts again there. It
// runs on its own goroutine, holding nothing. The lobby sets it when it
// is built.
func (m *RoomManager) SetReopenHandler(fn func(id uuid.UUID, r *Room)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onReopen = fn
}

func (m *RoomManager) reopened(r *Room) {
	m.mu.RLock()
	fn := m.onReopen
	m.mu.RUnlock()
	if fn != nil {
		fn(r.id, r)
	}
}

// Reopens is how many times the admin has undone past the game's end.
// The lobby compares it with the count it last saw, so an ending that was
// undone is noticed even when the game has ended again since.
func (r *Room) Reopens() int64 { return r.reopens.Load() }

// noteReopened runs the reopen handler, on a goroutine of its own: the
// handler takes the lobby's lock and waits for bot runners, which may be
// waiting for r.mu, and the caller holds it.
func (r *Room) noteReopened() {
	if fn := r.onReopen; fn != nil {
		go contain.Do(r.log, metrics.PanicLobby, func() { fn(r) }, "game_id", r.id)
	}
}
