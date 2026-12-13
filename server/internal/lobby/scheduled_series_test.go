package lobby

// Tests for scheduled_series.go (ADR 0215 §10, slice 8): a weekly series
// makes its next occurrence at doors-open, regulars come first and are
// dropped after two misses, and ending a series cancels what is upcoming.

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
)

// upcoming is the series' plan still waiting for its doors.
func (s *schedStack) upcoming(t *testing.T, series string) (schedule.Plan, bool) {
	t.Helper()
	all, err := s.cfg.Schedule.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range all {
		if it.Plan.SeriesID == series && it.Plan.Status == schedule.StatusScheduled {
			return it.Plan, true
		}
	}
	return schedule.Plan{}, false
}

func TestAWeeklySeriesAndItsRegulars(t *testing.T) {
	s := newSchedStack(t, nil)
	if code, _ := s.call(t, "POST", "/scheduled", s.ann.tok, map[string]any{
		"starts_at": s.now.Add(24 * time.Hour).UnixMilli(), "zone": "UTC", "every_weeks": 3}); code != http.StatusBadRequest {
		t.Errorf("every_weeks 3: %d, want 400", code)
	}
	v := s.schedule(t, s.ann, map[string]any{"every_weeks": 1, "players": 3})
	first := s.plan(t, v.ID)
	if first.SeriesID == "" || v.Series == nil || v.Series.EveryWeeks != 1 {
		t.Fatalf("not a series: %+v %+v", first, v.Series)
	}
	// Bea is a regular: she is reserved on this one too.
	code, raw := s.call(t, "PUT", "/scheduled/"+v.ID+"/regular", s.bea.tok, nil)
	if code != http.StatusOK {
		t.Fatalf("every week: %d %s", code, raw)
	}
	if got := s.view(t, raw); got.Series == nil || !got.Series.Regular || got.You == nil || got.You.State != "seat" {
		t.Errorf("Bea's view = %+v", got)
	}
	s.reserve(t, v.ID, s.cal)

	// Doors open: the next occurrence, a week on, has the host and the
	// regular, and nobody else.
	s.set(first.DoorsOpenAt())
	s.tick()
	next, ok := s.upcoming(t, first.SeriesID)
	if !ok || !next.StartsAt.Equal(first.StartsAt.AddDate(0, 0, 7)) {
		t.Fatalf("next occurrence = %+v, %v", next, ok)
	}
	if got := s.list(t, next.ID); got != "Ann:seat Bea:seat" {
		t.Errorf("next occurrence's list = %q", got)
	}
	// Only one upcoming occurrence counts against Ann's three.
	for n := 0; n < 2; n++ {
		s.schedule(t, s.ann, map[string]any{"starts_at": s.now.Add(time.Duration(30+n) * time.Hour).UnixMilli()})
	}

	// Bea misses the first occurrence and the second: her standing RSVP goes.
	s.set(first.GraceEndsAt().Add(time.Minute))
	s.tick()
	s.set(next.DoorsOpenAt())
	s.tick()
	s.set(next.GraceEndsAt().Add(time.Minute))
	s.tick()
	if regular, _ := s.cfg.Schedule.IsRegular(context.Background(), first.SeriesID, s.bea.id.String()); regular {
		t.Error("two misses kept Bea a regular")
	}
	third, ok := s.upcoming(t, first.SeriesID)
	if !ok {
		t.Fatal("no third occurrence")
	}
	// The third was made at the second's doors-open, before the second
	// miss was counted: Bea's place there stays a plain reservation.
	if got := s.list(t, third.ID); got != "Ann:seat Bea:seat" {
		t.Errorf("third occurrence's list = %q", got)
	}

	// Ending the series cancels the upcoming one, and no other follows.
	if code, raw := s.call(t, "DELETE", "/scheduled/"+third.ID+"/series", s.bea.tok, nil); code != http.StatusForbidden {
		t.Errorf("a non-host ended it: %d %s", code, raw)
	}
	if code, raw := s.call(t, "DELETE", "/scheduled/"+third.ID+"/series", s.ann.tok, nil); code != http.StatusOK {
		t.Fatalf("end: %d %s", code, raw)
	}
	if got := s.plan(t, third.ID); got.Status != schedule.StatusCancelled {
		t.Errorf("third after the end: %s", got.Status)
	}
	if _, ok := s.upcoming(t, first.SeriesID); ok {
		t.Error("an occurrence after the series ended")
	}
}

func TestCancellingOneOccurrenceKeepsTheSeries(t *testing.T) {
	s := newSchedStack(t, nil)
	v := s.schedule(t, s.ann, map[string]any{"every_weeks": 2})
	first := s.plan(t, v.ID)
	if code, raw := s.call(t, "DELETE", "/scheduled/"+v.ID, s.ann.tok, nil); code != http.StatusOK {
		t.Fatalf("cancel: %d %s", code, raw)
	}
	next, ok := s.upcoming(t, first.SeriesID)
	if !ok || !next.StartsAt.Equal(first.StartsAt.AddDate(0, 0, 14)) {
		t.Errorf("after one cancelled: %+v %v", next, ok)
	}
}
