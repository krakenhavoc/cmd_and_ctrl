package schedule

import (
	"testing"
	"time"
)

// TestNextStartKeepsTheLocalTimeAcrossDST: "Fridays at 19:30 New York"
// stays 19:30 when the clocks change (ADR 0215 §8).
func TestNextStartKeepsTheLocalTimeAcrossDST(t *testing.T) {
	ny, _ := time.LoadLocation("America/New_York")
	sr := Series{Weekday: time.Friday, Zone: "America/New_York", LocalTime: "19:30", EveryWeeks: 1}
	prev := time.Date(2027, 3, 12, 19, 30, 0, 0, ny) // before DST starts on 14 March
	next := sr.NextStart(prev.UTC(), prev.Add(-24*time.Hour))
	if got := next.In(ny); got.Weekday() != time.Friday || got.Hour() != 19 || got.Minute() != 30 || got.Day() != 19 {
		t.Errorf("next = %v, want Friday 19 March 19:30 New York", got)
	}
	if next.Sub(prev) != 7*24*time.Hour-time.Hour {
		t.Errorf("the gap is %v: the UTC instant should move an hour with DST", next.Sub(prev))
	}
	// Every other week, and never sooner than MinAhead from now.
	sr.EveryWeeks = 2
	if got := sr.NextStart(prev.UTC(), prev.Add(-time.Hour)).In(ny); got.Day() != 26 {
		t.Errorf("every other week = %v, want 26 March", got)
	}
	late := prev.AddDate(0, 0, 14).Add(-10 * time.Minute)
	if got := sr.NextStart(prev.UTC(), late).In(ny); got.Day() != 9 || got.Month() != time.April {
		t.Errorf("past MinAhead = %v, want 9 April", got)
	}
}

// TestNextStartAfterAMovedOccurrence: moving one occurrence leaves the
// series on its own weekday and time (#7649).
func TestNextStartAfterAMovedOccurrence(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	at := func(month time.Month, day, hh, mm int) time.Time {
		return time.Date(2027, month, day, hh, mm, 0, 0, ny)
	}
	for _, tc := range []struct {
		name  string
		local string
		every int
		moved time.Time
		want  time.Time
	}{
		// The series' slot is Friday 5 February.
		{"not moved", "19:30", 1, at(2, 5, 19, 30), at(2, 12, 19, 30)},
		{"another time that day", "19:30", 1, at(2, 5, 12, 0), at(2, 12, 19, 30)},
		{"three days later", "19:30", 1, at(2, 8, 19, 30), at(2, 12, 19, 30)},
		{"three days earlier", "19:30", 1, at(2, 2, 19, 30), at(2, 12, 19, 30)},
		{"every other week, three days later", "19:30", 2, at(2, 8, 19, 30), at(2, 19, 19, 30)},
		{"every other week, three days earlier", "19:30", 2, at(2, 2, 19, 30), at(2, 19, 19, 30)},
		// Four days off, the nearest Friday is the neighbouring week's.
		{"four days later", "19:30", 1, at(2, 9, 19, 30), at(2, 19, 19, 30)},
		{"four days earlier", "19:30", 1, at(2, 1, 19, 30), at(2, 5, 19, 30)},
		// A day apart in the zone, the same day in UTC, and the reverse.
		{"over midnight", "23:30", 1, at(2, 6, 0, 30), at(2, 12, 23, 30)},
		{"back over midnight", "00:15", 1, at(2, 4, 23, 45), at(2, 12, 0, 15)},
		// Friday 12 March, moved to and past the day the clocks go
		// forward (14 March); Friday 5 November, past the day they go
		// back (7 November).
		{"onto the spring change", "19:30", 1, at(3, 14, 0, 30), at(3, 19, 19, 30)},
		{"past the spring change", "23:30", 1, at(3, 15, 0, 15), at(3, 19, 23, 30)},
		{"past the autumn change", "00:15", 2, at(11, 8, 23, 45), at(11, 19, 0, 15)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sr := Series{Weekday: time.Friday, Zone: "America/New_York", LocalTime: tc.local, EveryWeeks: tc.every}
			got := sr.NextStart(tc.moved.UTC(), tc.moved.Add(-MinAhead))
			if !got.Equal(tc.want) {
				t.Errorf("moved to %v: next = %v, want %v", tc.moved, got.In(ny), tc.want)
			}
		})
	}

	// Whatever the day and hour of the game before, the next one is
	// later, and on the series' weekday.
	for wd := time.Sunday; wd <= time.Saturday; wd++ {
		sr := Series{Weekday: wd, Zone: "America/New_York", LocalTime: "00:00", EveryWeeks: 1}
		for h := 0; h < 14*24; h++ {
			prev := at(3, 8, 0, 0).Add(time.Duration(h) * time.Hour)
			got := sr.NextStart(prev, prev.Add(-24*time.Hour))
			if !got.After(prev) || got.In(ny).Weekday() != wd {
				t.Fatalf("a %v series after %v: next = %v", wd, prev, got.In(ny))
			}
		}
	}
}
