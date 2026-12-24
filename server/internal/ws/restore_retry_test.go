package ws

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// restore_retry_test.go: a restore point whose write failed is still
// owed to the disk, and is written as soon as the disk takes it.

// breakRestoreDir makes every restore-point write under dir fail, by
// putting a regular file where the directory was, and returns what puts
// the directory back with the files it had.
func breakRestoreDir(t *testing.T, dir string) (mend func()) {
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

func waitForRestoreSeq(t *testing.T, dir string, id uuid.UUID, want uint64) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for restoreFileSeq(t, dir, id) < want {
		if time.Now().After(deadline) {
			t.Fatalf("restore point on disk is still seq %d, want %d", restoreFileSeq(t, dir, id), want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// The shutdown flushes twice. A disk that refused the first write and
// takes the second must not cost the table its last moves.
func TestTheSecondShutdownFlushRetriesAFailedWrite(t *testing.T) {
	dir := t.TempDir()
	mgr := rateLimitedManager(t, dir, time.Hour)
	g := newPersistGame(t)
	room := mgr.Create(g)
	setLife(t, room, g.Seats[0].ID, 39) // written at once
	setLife(t, room, g.Seats[0].ID, 27) // held back

	mend := breakRestoreDir(t, dir)
	first := mgr.FlushRestorePoints()
	if first[g.ID] != FlushFailed {
		t.Fatalf("setup: the first flush = %q, want failed", first[g.ID])
	}
	mend()
	if got := first.Then(mgr.FlushRestorePoints())[g.ID]; got != FlushWritten {
		t.Errorf("the two flushes together = %q, want written", got)
	}
	if got := restoreFileSeq(t, dir, g.ID); got != room.Seq() {
		t.Errorf("disk has seq %d after the second flush, want the live %d", got, room.Seq())
	}
}

// A table that goes quiet right after a failed write has no later commit
// to write it, so the timer must.
func TestAQuietTableRetriesAFailedWrite(t *testing.T) {
	const every = 100 * time.Millisecond
	dir := t.TempDir()
	mgr := rateLimitedManager(t, dir, every)
	g := newPersistGame(t)
	room := mgr.Create(g)
	setLife(t, room, g.Seats[0].ID, 39)

	mend := breakRestoreDir(t, dir)
	time.Sleep(every)
	setLife(t, room, g.Seats[0].ID, 27) // tried at once, and refused
	time.Sleep(3 * every)               // and refused again by the timer
	mend()
	waitForRestoreSeq(t, dir, g.ID, room.Seq())
}

// While the disk refuses, a newer clean state replaces the one owed, and
// only the newest is written.
func TestARetryWritesTheNewestCleanState(t *testing.T) {
	dir := t.TempDir()
	mgr := rateLimitedManager(t, dir, time.Hour)
	g := newPersistGame(t)
	room := mgr.Create(g)
	seat := g.Seats[0].ID
	setLife(t, room, seat, 39)
	setLife(t, room, seat, 30)

	mend := breakRestoreDir(t, dir)
	room.FlushRestorePoint()
	setLife(t, room, seat, 20)
	newest := room.Seq()
	room.FlushRestorePoint()
	mend()
	room.FlushRestorePoint()
	if got := restoreFileSeq(t, dir, g.ID); got != newest {
		t.Errorf("disk has seq %d, want the newest clean state %d", got, newest)
	}
	if got := room.FlushRestorePoint(); got != FlushNothingPending {
		t.Errorf("a flush after the write went through = %q, want nothing pending", got)
	}
}

// A room that writes on every commit has no interval to wait out, and
// still must not retry in a loop.
func TestARetryIsNeverImmediate(t *testing.T) {
	dir := t.TempDir()
	mgr := rateLimitedManager(t, dir, 0)
	g := newPersistGame(t)
	room := mgr.Create(g)
	setLife(t, room, g.Seats[0].ID, 39)

	mend := breakRestoreDir(t, dir)
	defer mend()
	setLife(t, room, g.Seats[0].ID, 27)
	attempt := func() time.Time {
		room.mu.Lock()
		defer room.mu.Unlock()
		return room.restoreLastWrite
	}
	first := attempt()
	time.Sleep(100 * time.Millisecond)
	if got := attempt(); !got.Equal(first) {
		t.Errorf("the write was tried again %v after it failed", got.Sub(first))
	}
}

// A room that was deleted or released between the failure and the retry
// writes nothing.
func TestARetryDoesNotOutliveItsRoom(t *testing.T) {
	const every = 50 * time.Millisecond
	for _, tc := range []struct {
		name  string
		leave func(*RoomManager, uuid.UUID)
	}{
		{"deleted", (*RoomManager).Delete},
		{"released", (*RoomManager).Release},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			mgr := rateLimitedManager(t, dir, every)
			g := newPersistGame(t)
			room := mgr.Create(g)
			setLife(t, room, g.Seats[0].ID, 39)

			mend := breakRestoreDir(t, dir)
			setLife(t, room, g.Seats[0].ID, 27)
			if got := room.FlushRestorePoint(); got == FlushWritten {
				t.Fatal("setup: the write went through")
			}
			// The room leaves while the disk still refuses, so the file
			// that comes back with the directory is the first one.
			tc.leave(mgr, g.ID)
			mend()
			time.Sleep(4 * every)
			room.FlushRestorePoint()
			if got := restoreFileSeq(t, dir, g.ID); got != 1 {
				t.Errorf("disk has seq %d after the room left, want the 1 it had", got)
			}
		})
	}
}

// An ended table whose final state cannot be written is dropped, not
// retried: its older file is a live game (#2919).
func TestAnEndedTableIsNotRetried(t *testing.T) {
	dir := t.TempDir()
	mgr := rateLimitedManager(t, dir, time.Hour)
	g := newPersistGame(t)
	room := mgr.Create(g)
	setLife(t, room, g.Seats[0].ID, 39)
	setLife(t, room, g.Seats[0].ID, 30)

	mend := breakRestoreDir(t, dir)
	room.FlushRestorePoint() // the live state is owed
	if _, _, err := room.Apply(g.Seats[0].ID, func() error {
		g.WithWriteLock(func() { g.State = game.StateEnded })
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	mend()
	if got := room.FlushRestorePoint(); got != FlushNothingPending {
		t.Errorf("flush after the ended state was refused = %q, want nothing pending", got)
	}
}
