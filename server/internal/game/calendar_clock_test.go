package game

import (
	"testing"
	"time"
)

func TestCalendarReadsTheServerClockInUTC(t *testing.T) {
	zone := time.FixedZone("UTC+9", 9*3600)
	defer SetWallClockNowForTest(func() time.Time { return time.Date(2026, time.December, 7, 2, 30, 0, 0, zone) })()
	g := &Game{}
	got := g.CalendarNowForEffect()
	if got.Month() != time.December || got.Day() != 6 || got.Hour() != 17 {
		t.Errorf("the calendar is %v, want 6 December 17:30 UTC", got)
	}
}

func TestCalendarHourTwelve(t *testing.T) {
	for hour, want := range map[int]int{0: 12, 1: 1, 11: 11, 12: 12, 13: 1, 23: 11} {
		if got := CalendarHourTwelve(time.Date(2026, 1, 1, hour, 0, 0, 0, time.UTC)); got != want {
			t.Errorf("hour %d reads %d, want %d", hour, got, want)
		}
	}
}

func TestCalendarSeason(t *testing.T) {
	for month, want := range map[time.Month]string{
		time.January: "winter", time.February: "winter", time.March: "spring", time.May: "spring",
		time.June: "summer", time.August: "summer", time.September: "autumn", time.November: "autumn",
		time.December: "winter",
	} {
		if got := CalendarSeason(time.Date(2026, month, 15, 0, 0, 0, 0, time.UTC)); got != want {
			t.Errorf("%v is %s, want %s", month, got, want)
		}
	}
}
