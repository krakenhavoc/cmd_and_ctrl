package lobby

// Tests for scheduled_notify.go (ADR 0215 §9): which changes to a plan
// tell whom what. The notifier's switch and window are notify's, tested
// there; here a recording notifier hears every note.

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
)

type recordingNotifier struct {
	mu    sync.Mutex
	notes []notify.PlanNote
}

func (r *recordingNotifier) TableFilled(uuid.UUID, uuid.UUID)           {}
func (r *recordingNotifier) TableStarted(uuid.UUID)                     {}
func (r *recordingNotifier) TableIdleWarning(uuid.UUID, time.Time, int) {}
func (r *recordingNotifier) Scheduled(_ context.Context, n []notify.PlanNote) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.notes = append(r.notes, n...)
}

// take waits for the notes the goroutines delivered, and clears them:
// "event:discordID" sorted.
func (r *recordingNotifier) take(t *testing.T, want int) []string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		r.mu.Lock()
		n := len(r.notes)
		r.mu.Unlock()
		if n >= want || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	r.mu.Lock()
	defer r.mu.Unlock()
	names := map[notify.PlanEvent]string{notify.PlanSeat: "seat", notify.PlanPromoted: "promoted",
		notify.PlanDoorsOpen: "open", notify.PlanMoved: "moved", notify.PlanCancelled: "cancelled"}
	var out []string
	for _, n := range r.notes {
		out = append(out, names[n.Event]+":"+n.DiscordID)
	}
	r.notes = nil
	sort.Strings(out)
	return out
}

func TestScheduledGamesDMs(t *testing.T) {
	s := newSchedStack(t, nil)
	rec := &recordingNotifier{}
	s.lobby.SetTableEvents(rec)
	p := s.schedule(t, s.ann, map[string]any{"players": 2})

	s.reserve(t, p.ID, s.bea, s.cal)
	if got := rec.take(t, 1); strings.Join(got, " ") != "seat:d-bea" {
		t.Errorf("reservations: %v, want only Bea's seat (Cal waits)", got)
	}
	// Bea leaves: Cal is off the waitlist.
	if code, raw := s.call(t, "DELETE", "/scheduled/"+p.ID+"/rsvp", s.bea.tok, nil); code != http.StatusOK {
		t.Fatalf("leave: %d %s", code, raw)
	}
	if got := rec.take(t, 1); strings.Join(got, " ") != "promoted:d-cal" {
		t.Errorf("after Bea left: %v", got)
	}
	// A move tells everyone on the list but the host.
	s.reserve(t, p.ID, s.dee)
	rec.take(t, 0)
	moved := s.now.Add(25 * time.Hour).UnixMilli()
	if code, raw := s.call(t, "PATCH", "/scheduled/"+p.ID, s.ann.tok, map[string]any{"starts_at": moved}); code != http.StatusOK {
		t.Fatalf("move: %d %s", code, raw)
	}
	if got := rec.take(t, 2); strings.Join(got, " ") != "moved:d-cal moved:d-dee" {
		t.Errorf("after the move: %v", got)
	}
	// Doors-open tells everyone holding a seat, the host included.
	s.set(s.plan(t, p.ID).DoorsOpenAt())
	s.tick()
	if got := rec.take(t, 2); strings.Join(got, " ") != "open:d-ann open:d-cal" {
		t.Errorf("at doors-open: %v", got)
	}

	// A cancel tells the list.
	q := s.schedule(t, s.bea, nil)
	s.reserve(t, q.ID, s.eve)
	rec.take(t, 1)
	if code, raw := s.call(t, "DELETE", "/scheduled/"+q.ID, s.bea.tok, nil); code != http.StatusOK {
		t.Fatalf("cancel: %d %s", code, raw)
	}
	if got := rec.take(t, 1); strings.Join(got, " ") != "cancelled:d-eve" {
		t.Errorf("after the cancel: %v", got)
	}
}
