package lobby

// panic_test.go — ADR 0244 (#7507): the lobby's half of keeping a panic
// to its table.

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

type evictions chan uuid.UUID

func (e evictions) EvictGame(uuid.UUID) int { panic("told players the table was deleted") }
func (e evictions) EvictAfterPanic(id uuid.UUID) int {
	e <- id
	return 0
}

func drawOne(t *testing.T, l *Lobby, id, seat uuid.UUID) {
	t.Helper()
	g := l.RoomOf(id).Game
	if _, _, err := l.RoomOf(id).Apply(seat, func() error { return g.DrawCard(seat) }); err != nil {
		t.Fatalf("draw at %s: %v", id, err)
	}
}

// Done when, 1, from the lobby: one table closes, the other plays, and a
// restart brings the closed one back with its row still open.
func TestTableClosedByAPanicLeavesTheRestOfTheLobby(t *testing.T) {
	t.Cleanup(contain.Enable())
	dir := t.TempDir()
	l, _ := newDurableLobby(t, dir)
	gone := make(evictions, 1)
	l.SetEvictor(gone)
	bad, badSeat, _ := startTwoSeatGame(t, l, "Bad")
	good, goodSeat, _ := startTwoSeatGame(t, l, "Good")
	drawOne(t, l, bad.ID, badSeat)
	file := fileBytes(t, restorePointFor(dir, bad.ID))

	room := l.RoomOf(bad.ID)
	for i := 0; i < ws.MaxTablePanics; i++ {
		_, _, err := room.Apply(badSeat, func() error {
			room.Game.WithWriteLock(func() { panic("an effect with a bug") })
			return nil
		})
		if err == nil {
			t.Fatal("a commit that panicked reported success")
		}
	}
	select {
	case id := <-gone:
		if id != bad.ID {
			t.Fatalf("evicted %s, want %s", id, bad.ID)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the closed table's players were never told")
	}
	if _, err := l.Get(bad.ID); !errors.Is(err, ErrGameNotFound) {
		t.Errorf("Get(closed table) = %v, want ErrGameNotFound", err)
	}
	drawOne(t, l, good.ID, goodSeat)
	if _, err := l.Create("New"); err != nil {
		t.Errorf("creating a table after the panic: %v", err)
	}

	rec := storedState(t, dir, bad.ID)
	if rec.State != string(game.StateActive) || rec.EndedAt != nil || rec.Outcome != "" {
		t.Errorf("the closed table's row = %q ended %v outcome %q, want it still active", rec.State, rec.EndedAt, rec.Outcome)
	}
	if !bytes.Equal(fileBytes(t, restorePointFor(dir, bad.ID)), file) {
		t.Error("the closed table's restore point changed")
	}
	l2, _ := newDurableLobby(t, dir)
	l2.RestoreFromDisk(quietLogger())
	for _, id := range []uuid.UUID{bad.ID, good.ID} {
		if _, err := l2.Get(id); err != nil {
			t.Errorf("after a restart, Get(%s) = %v", id, err)
		}
	}
	drawOne(t, l2, bad.ID, badSeat)
}

// Done when, 2, from the lobby: the table whose file panics keeps its
// file and its row, so a build with the fix brings it back.
func TestBootWithARestoreFileThatPanics(t *testing.T) {
	t.Cleanup(contain.Enable())
	dir := t.TempDir()
	l, _ := newDurableLobby(t, dir)
	bad, badSeat, _ := startTwoSeatGame(t, l, "Bad")
	good, goodSeat, _ := startTwoSeatGame(t, l, "Good")
	prev := game.CatalogManaAbilities
	t.Cleanup(func() { game.CatalogManaAbilities = prev })
	rowWorks := func(key string) []game.ManaAbilityShape {
		if key == "oracle-bomb" {
			return make([]game.ManaAbilityShape, 1)
		}
		return nil
	}
	game.CatalogManaAbilities = rowWorks
	g := l.RoomOf(bad.ID).Game
	g.WithWriteLock(func() {
		c := &g.Seats[0].Library.Cards[0]
		c.OracleID, c.ManaAbilities = "oracle-bomb", make([]game.ManaAbilityShape, 1)
	})
	drawOne(t, l, bad.ID, badSeat)
	drawOne(t, l, good.ID, goodSeat)

	game.CatalogManaAbilities = func(key string) []game.ManaAbilityShape {
		if key == "oracle-bomb" {
			panic("a card whose catalog row has a bug")
		}
		return nil
	}
	l2, _ := newDurableLobby(t, dir)
	if n := l2.RestoreFromDisk(quietLogger()); n != 1 {
		t.Fatalf("restored %d tables, want 1", n)
	}
	if _, err := l2.Get(good.ID); err != nil {
		t.Errorf("the good table: %v", err)
	}
	if rec := storedState(t, dir, bad.ID); rec.State != string(game.StateActive) || rec.EndedAt != nil {
		t.Errorf("the bad table's row = %q ended %v, want it still active", rec.State, rec.EndedAt)
	}

	game.CatalogManaAbilities = rowWorks
	l3, _ := newDurableLobby(t, dir)
	if n := l3.RestoreFromDisk(quietLogger()); n != 2 {
		t.Errorf("with the bug fixed, restored %d tables, want 2", n)
	}
}

// Two crashes in the middle of the same table's work set it aside; its
// row stays open and an admin can let it back.
func TestQuarantinedTableIsKeptAndReleased(t *testing.T) {
	t.Cleanup(contain.Enable())
	dir := t.TempDir()
	l, _ := newDurableLobby(t, dir)
	meta, seat, _ := startTwoSeatGame(t, l, "Cursed")
	drawOne(t, l, meta.ID, seat)

	var last *Lobby
	for crash := 1; crash <= 2; crash++ {
		busy := filepath.Join(dir, "busy")
		if err := os.MkdirAll(busy, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(busy, meta.ID.String()), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		next, mgr := newDurableLobby(t, dir)
		mgr.ArmBootMeasurement()
		if n, want := next.RestoreFromDisk(quietLogger()), 2-crash; n != want {
			t.Fatalf("after crash %d restored %d tables, want %d", crash, n, want)
		}
		last = next
	}
	if rec := storedState(t, dir, meta.ID); rec.State != string(game.StateActive) || rec.EndedAt != nil {
		t.Errorf("the quarantined table's row = %q ended %v, want it still active", rec.State, rec.EndedAt)
	}

	a := newHMAC(t)
	srv := httptest.NewServer(Handler(Config{Lobby: last, Auth: a, AdminToken: "shared-admin-token"}))
	t.Cleanup(srv.Close)
	call := func(path, token string) (int, RestoreDeferredResult) {
		t.Helper()
		resp := postJSON(t, srv, path, token, nil)
		defer resp.Body.Close()
		var res RestoreDeferredResult
		if resp.StatusCode == http.StatusOK {
			if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
				t.Fatal(err)
			}
		}
		return resp.StatusCode, res
	}
	admin := adminSession(t, a)
	if code, res := call("/admin/capacity/restore-deferred", admin); code != 200 || res.Restored != 0 || res.Quarantined != 1 {
		t.Errorf("a hot restore: %d %+v, want 200 with one quarantined and none restored", code, res)
	}
	release := "/admin/games/" + meta.ID.String() + "/release-quarantine"
	if code, _ := call(release, ""); code != http.StatusUnauthorized {
		t.Errorf("release with no credential: %d, want 401", code)
	}
	if code, res := call(release, admin); code != 200 || res.Restored != 1 || res.Quarantined != 0 {
		t.Errorf("release: %d %+v, want 200 with the table restored", code, res)
	}
	drawOne(t, last, meta.ID, seat)
	if code, _ := call(release, admin); code != http.StatusNotFound {
		t.Errorf("a second release: %d, want 404", code)
	}
}

// A watcher that panics starts again, and stops for good once its table
// is closed.
func TestWatcherSurvivesAPanic(t *testing.T) {
	t.Cleanup(contain.Enable())
	old := panicRetryWait
	panicRetryWait = time.Millisecond
	t.Cleanup(func() { panicRetryWait = old })
	l, _ := newDurableLobby(t, t.TempDir())
	meta, _, _ := startTwoSeatGame(t, l, "Watched")
	l.mu.Lock()
	entry := l.games[meta.ID]
	l.mu.Unlock()

	runs := 0
	l.watchContained(entry, func() {
		if runs++; runs == 1 {
			panic("a watcher with a bug")
		}
	})
	if runs != 2 {
		t.Errorf("the watcher ran %d times, want 2", runs)
	}
	l.watchContained(entry, func() { runs++; panic("a watcher with a bug") })
	if want := 2 + ws.MaxTablePanics - 1; runs != want {
		t.Errorf("the watcher ran %d times, want %d: until the table closed", runs, want)
	}
}
