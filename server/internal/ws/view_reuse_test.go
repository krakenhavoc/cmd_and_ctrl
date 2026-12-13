package ws

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// view_reuse_test.go pins #3615's view reuse: the room keeps its last
// projection and hands it out again while the game has not been written
// (Room.viewLocked). What must never happen is a frame that misses a
// write, or a stamp, or one caller's frame reaching into another's.

// A write that does not go through Apply still reaches the next frame:
// the reuse is keyed on the game's own write lock, not on the room's seq.
func TestViewReuseSeesAGameWriteOutsideApply(t *testing.T) {
	r, human, _, _ := seatKindsRoom(t)
	if got := len(r.ViewFor(human.String()).Seats); got != 3 {
		t.Fatalf("seats = %d, want 3", got)
	}
	if _, err := r.Game.AddPlayer("Late", []game.Card{{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"}}); err != nil {
		t.Fatalf("AddPlayer: %v", err)
	}
	if got := len(r.ViewFor(human.String()).Seats); got != 4 {
		t.Errorf("after a write outside Apply, seats = %d, want 4: a kept view was reused past a write", got)
	}
}

// The room's stamps are read fresh on every frame, a reused projection
// or not, and a stamp never stays on the kept projection.
func TestViewReuseRestampsEveryFrame(t *testing.T) {
	r, human, _, _ := seatKindsRoom(t)
	mat := func() string {
		for _, s := range r.ViewFor(human.String()).Seats {
			if s.ID == human.String() {
				return s.PlaymatURL
			}
		}
		t.Fatal("the human's seat is missing from the view")
		return ""
	}
	if got := mat(); got != "" {
		t.Fatalf("playmat before = %q, want none", got)
	}
	r.SetPlaymat(human, "/playmats/a.webp")
	if got := mat(); got != "/playmats/a.webp" {
		t.Errorf("playmat after SetPlaymat = %q: the stamp did not reach a reused view", got)
	}
	r.SetPlaymat(human, "")
	if got := mat(); got != "" {
		t.Errorf("playmat after clearing it = %q: a stamp stayed on the kept view", got)
	}
}

// Two frames of the same instant share the projection but not the seat
// list the stamps write into, so editing one frame's seats (as a stamp
// does) leaves the next frame alone.
func TestViewReuseDoesNotShareSeats(t *testing.T) {
	r, _, _, _ := seatKindsRoom(t)
	a, _, err := r.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	name := a.Seats[0].Name
	a.Seats[0].Name = "changed"
	b, _, err := r.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if b.Seats[0].Name != name {
		t.Errorf("second frame's seat name = %q, want %q: two frames share a Seats slice", b.Seats[0].Name, name)
	}
}
