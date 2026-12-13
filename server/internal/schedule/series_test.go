package schedule

import (
	"testing"
	"time"
)

// TestNextStartKeepsTheLocalTimeAcrossDST: "Fridays at 19:30 New York"
// stays 19:30 when the clocks change (ADR 0215 §8).
func TestNextStartKeepsTheLocalTimeAcrossDST(t *testing.T) {
	ny, _ := time.LoadLocation("America/New_York")
	sr := Series{Zone: "America/New_York", LocalTime: "19:30", EveryWeeks: 1}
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
