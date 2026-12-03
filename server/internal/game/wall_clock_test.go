package game

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// fakeWall is a settable time source for the table clock (S7-27).
type fakeWall struct {
	mu  sync.Mutex
	now time.Time
}

func (f *fakeWall) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeWall) Add(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

func useFakeWall(t *testing.T) *fakeWall {
	t.Helper()
	f := &fakeWall{now: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}
	t.Cleanup(SetWallClockNowForTest(f.Now))
	return f
}

func startTimer(t *testing.T, g *Game, length time.Duration) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	g.WithWriteLock(func() {
		var err error
		id, err = g.StartWallTimerForEffect(g.Seats[0].ID, uuid.New(), length)
		if err != nil {
			t.Fatal(err)
		}
	})
	return id
}

func wantRemaining(t *testing.T, g *Game, id uuid.UUID, want time.Duration) {
	t.Helper()
	left, ok := g.WallTimerRemaining(id)
	if !ok || left != want {
		t.Fatalf("timer left %v (exists %v), want %v", left, ok, want)
	}
}

// The table clock runs on the server's time from the game's creation, and
// a timer counts down against it until it ends.
func TestAWallTimerRunsOnTheServerClock(t *testing.T) {
	wall := useFakeWall(t)
	g := newActiveGame(t)
	wall.Add(time.Minute)
	if got := g.WallClockElapsed(); got != time.Minute {
		t.Fatalf("clock %v, want 1m", got)
	}
	id := startTimer(t, g, 10*time.Second)
	wantRemaining(t, g, id, 10*time.Second)
	wall.Add(4 * time.Second)
	wantRemaining(t, g, id, 6*time.Second)
	var ended bool
	g.ReadSnapshot(func() { ended = g.WallTimerEndedLocked(id) })
	if ended {
		t.Fatal("ended with 6s to go")
	}
	wall.Add(7 * time.Second)
	wantRemaining(t, g, id, 0)
	g.ReadSnapshot(func() { ended = g.WallTimerEndedLocked(id) })
	if !ended {
		t.Fatal("not ended after its length")
	}
}

// Owner answer Q11 (a): the clock stands still while the table is held (a
// seat disconnected, or the game not active), and a timer with it.
func TestAWallTimerStandsStillWhileTheClockIsHeld(t *testing.T) {
	wall := useFakeWall(t)
	g := newActiveGame(t)
	id := startTimer(t, g, 30*time.Second)
	wall.Add(10 * time.Second)
	g.SetWallClockHeld(true)
	g.SetWallClockHeld(true) // a repeat changes nothing
	if !g.WallClockHeld() {
		t.Fatal("not held")
	}
	wall.Add(time.Hour)
	wantRemaining(t, g, id, 20*time.Second)
	g.SetWallClockHeld(false)
	wall.Add(5 * time.Second)
	wantRemaining(t, g, id, 15*time.Second)
	if got := g.WallClockElapsed(); got != 15*time.Second {
		t.Fatalf("clock %v, want 15s of running time", got)
	}
}

// A timer survives a restore with the running time it had when the
// snapshot was taken. The hours the server was down do not count, and the
// restored table's clock runs from the restore.
func TestAWallTimerSurvivesARestore(t *testing.T) {
	wall := useFakeWall(t)
	g := newActiveGame(t)
	wall.Add(3 * time.Minute) // the clock's own reading is not in the file
	id := startTimer(t, g, time.Minute)
	wall.Add(25 * time.Second)
	snap := throughJSON(t, g.CaptureSnapshot())
	if !snap.Restorable() {
		t.Fatalf("a running timer blocks a restore: %+v", snap.Continuations)
	}
	wall.Add(6 * time.Hour) // the server is down
	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatal(err)
	}
	wantRemaining(t, r, id, 35*time.Second)
	if len(r.WallTimers) != 1 || r.WallTimers[0].Controller != g.Seats[0].ID || r.WallTimers[0].LengthMS != 60000 {
		t.Fatalf("restored timers %+v", r.WallTimers)
	}
	wall.Add(5 * time.Second)
	wantRemaining(t, r, id, 30*time.Second)
	if got := r.WallClockElapsed(); got != 5*time.Second {
		t.Fatalf("restored clock %v, want 5s since the restore", got)
	}
}

// A snapshot with no timer carries nothing for S7-27 (omitempty, no
// schema bump).
func TestAGameWithNoWallTimerWritesNone(t *testing.T) {
	useFakeWall(t)
	g := newActiveGame(t)
	if snap := g.CaptureSnapshot(); snap.WallTimers != nil {
		t.Fatalf("timers %+v in a game with none", snap.WallTimers)
	}
}

// An undo takes away a timer the undone action started, and keeps one
// started before; it does not give real time back.
func TestUndoTakesATimerBackButNotTheClock(t *testing.T) {
	wall := useFakeWall(t)
	g := newActiveGame(t)
	kept := startTimer(t, g, time.Minute)
	pre := g.Clone()
	gone := startTimer(t, g, time.Minute)
	wall.Add(20 * time.Second)
	g.WithWriteLock(func() { g.RestoreFrom(pre) })
	if _, ok := g.WallTimerRemaining(gone); ok {
		t.Fatal("the undone timer is still running")
	}
	wantRemaining(t, g, kept, 40*time.Second)
	if got := g.WallClockElapsed(); got != 20*time.Second {
		t.Fatalf("clock %v after the undo, want 20s", got)
	}
}

// Stopping a timer removes it; a timer of no length is refused.
func TestStopAndRefuseAWallTimer(t *testing.T) {
	useFakeWall(t)
	g := newActiveGame(t)
	id := startTimer(t, g, time.Second)
	g.WithWriteLock(func() {
		g.StopWallTimerForEffect(id)
		g.StopWallTimerForEffect(uuid.New())
		if _, err := g.StartWallTimerForEffect(g.Seats[0].ID, uuid.Nil, 0); !errors.Is(err, ErrInvalidParam) {
			t.Fatalf("a zero timer: %v", err)
		}
	})
	if _, ok := g.WallTimerRemaining(id); ok || len(g.WallTimers) != 0 {
		t.Fatalf("timers %+v after the stop", g.WallTimers)
	}
}
