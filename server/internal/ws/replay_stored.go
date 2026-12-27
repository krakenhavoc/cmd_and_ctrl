package ws

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// replay_stored.go answers for the files of a table that has no room: the
// lobby serves a finished game's replay whether or not the table is in
// memory (#9027).

// ReplayPath is Room.ReplayPath for a game that need not have a room: the
// plain path of its replay, or "" when nothing is kept on disk. Read it with
// replayfile.Open.
func (m *RoomManager) ReplayPath(id uuid.UUID) string {
	dir := m.DumpDir()
	if dir == "" {
		return ""
	}
	return replayPath(dir, id)
}

// MayComeBackUnfinished reports whether the game has a restore point on disk
// that could bring it back still being played. A crash can leave one a few
// seconds older than the ending the lobby recorded (restore_rate.go), and the
// load cap or a quarantine can then keep that table out of memory. A file
// that cannot be read says nothing about the game, so it counts as one.
func (m *RoomManager) MayComeBackUnfinished(id uuid.UUID) bool {
	dir := m.DumpDir()
	if dir == "" {
		return false
	}
	f, err := os.Open(restorePointPath(dir, id))
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	if err != nil {
		return true
	}
	defer func() { _ = f.Close() }()
	var file struct {
		Snapshot struct {
			State game.State `json:"state"`
		} `json:"snapshot"`
	}
	return json.NewDecoder(f).Decode(&file) != nil || file.Snapshot.State != game.StateEnded
}
