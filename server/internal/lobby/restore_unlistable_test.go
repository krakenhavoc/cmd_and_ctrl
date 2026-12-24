package lobby

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics/metricstest"
)

// blockRestoreDir makes <dir>/restore impossible to list, by putting a
// regular file where the directory was (a permission change would not
// stop a test run as root), and returns what puts it back.
func blockRestoreDir(t *testing.T, dir string) (unblock func()) {
	t.Helper()
	restore := filepath.Join(dir, "restore")
	aside := restore + ".aside"
	if err := os.Rename(restore, aside); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(restore, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Helper()
		if err := os.Remove(restore); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(aside, restore); err != nil {
			t.Fatal(err)
		}
	}
}

// A boot that cannot list the restore directory knows nothing about any
// table, so it must close no row. The tables come back once the
// directory reads again, at the next boot or by the hot restore, and
// record their real result when they end.
func TestAnUnlistableRestoreDirectoryClosesNoRows(t *testing.T) {
	for _, tc := range []struct {
		name string
		hot  bool
	}{{"next boot", false}, {"hot restore", true}} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			l, _ := newDurableLobby(t, dir)
			meta, alice, _ := startTwoSeatGame(t, l, "Still going")
			unblock := blockRestoreDir(t, dir)

			back, mgr := newDurableLobby(t, dir)
			if n := back.RestoreFromDisk(quietLogger()); n != 0 {
				t.Fatalf("restored %d games from a directory that cannot be listed", n)
			}
			if rec := storedState(t, dir, meta.ID); rec.State != string(game.StateActive) || rec.EndedAt != nil {
				t.Errorf("after the bad boot the row is %q, ended_at %v; want it left active", rec.State, rec.EndedAt)
			}
			if res := back.RestoreDeferred(quietLogger()); res.Failed != 1 {
				t.Errorf("hot restore over the same directory = %+v, want the failure reported", res)
			}

			unblock()
			if tc.hot {
				if res := back.RestoreDeferred(quietLogger()); res.Restored != 1 || res.Failed != 0 {
					t.Fatalf("hot restore = %+v, want the table back", res)
				}
			} else {
				back, mgr = newDurableLobby(t, dir)
				if n := back.RestoreFromDisk(quietLogger()); n != 1 {
					t.Fatalf("restored %d games, want 1", n)
				}
			}
			if rec := storedState(t, dir, meta.ID); rec.State != string(game.StateActive) || rec.EndedAt != nil {
				t.Errorf("the table is back but its row is %q, ended_at %v", rec.State, rec.EndedAt)
			}

			room := mgr.Get(meta.ID)
			if _, _, err := room.Apply(alice, func() error { return room.Game.Concede(alice) }); err != nil {
				t.Fatal(err)
			}
			if _, err := back.Get(meta.ID); err != nil { // reading the table records its end
				t.Fatal(err)
			}
			rec := storedState(t, dir, meta.ID)
			if rec.State != string(game.StateEnded) || rec.WinnerSeat == nil || rec.Outcome == "" {
				t.Errorf("finished row = %q, winner %v, outcome %q; want the real result", rec.State, rec.WinnerSeat, rec.Outcome)
			}
		})
	}
}

// A restore directory that was never made is an empty one, not a
// failure: its rows have nothing to come back from.
func TestAMissingRestoreDirectoryStillClosesRows(t *testing.T) {
	dir := t.TempDir()
	l, _ := newDurableLobby(t, dir)
	meta, _, _ := startTwoSeatGame(t, l, "Never snapshotted")
	if err := os.RemoveAll(filepath.Join(dir, "restore")); err != nil {
		t.Fatal(err)
	}

	l2, _ := newDurableLobby(t, dir)
	l2.RestoreFromDisk(quietLogger())
	if got := storedState(t, dir, meta.ID).State; got != string(game.StateEnded) {
		t.Errorf("row state = %q, want ended", got)
	}
	if res := l2.RestoreDeferred(quietLogger()); res.Failed != 0 {
		t.Errorf("hot restore = %+v, want no failure", res)
	}
}

// A hot restore that cannot list the directory counted no table, so it
// must not report the deferred ones as back.
func TestAnUnlistableHotRestoreKeepsTheDeferredGauge(t *testing.T) {
	dir := t.TempDir()
	l, _ := newDurableLobby(t, dir)
	startTwoSeatGame(t, l, "Any table")
	unblock := blockRestoreDir(t, dir)
	defer unblock()

	metrics.SetBootRestoreDeferred(3)
	t.Cleanup(func() { metrics.SetBootRestoreDeferred(0) })
	l.RestoreDeferred(quietLogger())
	if got := metricstest.Value(t, "cmdctrl_boot_restore_deferred_games", nil); got != 3 {
		t.Errorf("cmdctrl_boot_restore_deferred_games = %v, want the 3 it had", got)
	}
}
