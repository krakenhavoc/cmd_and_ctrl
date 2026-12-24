package lobby

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// flakyStore fails the next LoadGame of each game in failing, then
// answers as the store under it does: a database that was busy or slow
// for one read.
type flakyStore struct {
	Store
	failing map[uuid.UUID]bool
}

func (s *flakyStore) LoadGame(ctx context.Context, id uuid.UUID) (GameRecord, []SeatRecord, error) {
	if s.failing[id] {
		delete(s.failing, id)
		return GameRecord{}, nil, errors.New("database is locked")
	}
	return s.Store.LoadGame(ctx, id)
}

// A database read that fails while a restored table is being paired with
// its rows must not destroy the table: its restore point, its replay and
// its row stay, the other tables come back, and the next pass, with the
// server still up, brings it back too.
func TestAStoreErrorDuringTheRestoreKeepsTheTable(t *testing.T) {
	dir := t.TempDir()
	l, _ := newDurableLobby(t, dir)
	unlucky, _, _ := startTwoSeatGame(t, l, "Unlucky")
	other, _, _ := startTwoSeatGame(t, l, "Other")
	want := fileBytes(t, restorePointFor(dir, unlucky.ID))
	replay := filepath.Join(dir, "replays", unlucky.ID.String()+".jsonl")
	if _, err := os.Stat(replay); err != nil {
		t.Fatalf("the table has no replay to lose: %v", err)
	}

	l2, mgr2 := newDurableLobby(t, dir)
	l2.store = &flakyStore{Store: l2.store, failing: map[uuid.UUID]bool{unlucky.ID: true}}
	if n := l2.RestoreFromDisk(quietLogger()); n != 1 {
		t.Fatalf("restored %d games, want 1", n)
	}
	if mgr2.Get(other.ID) == nil {
		t.Error("the other table did not come back")
	}
	if mgr2.Get(unlucky.ID) != nil {
		t.Error("a room with no lobby entry is still registered")
	}
	got, err := os.ReadFile(restorePointFor(dir, unlucky.ID))
	if err != nil {
		t.Fatalf("one failed database read deleted the table's restore point: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Error("the restore point changed")
	}
	if _, err := os.Stat(replay); err != nil {
		t.Errorf("one failed database read deleted the table's replay: %v", err)
	}
	if rec := storedState(t, dir, unlucky.ID); rec.State != string(game.StateActive) || rec.EndedAt != nil {
		t.Errorf("row = %q, ended_at %v; want it left active", rec.State, rec.EndedAt)
	}

	if res := l2.RestoreDeferred(quietLogger()); res.Restored != 1 || res.Failed != 0 {
		t.Fatalf("hot restore = %+v, want the one table back", res)
	}
	meta, err := l2.Get(unlucky.ID)
	if err != nil {
		t.Fatalf("the table did not come back: %v", err)
	}
	if meta.State != string(game.StateActive) || len(meta.Players) != 2 {
		t.Errorf("came back as %q with %d seats, want active with 2", meta.State, len(meta.Players))
	}
}
