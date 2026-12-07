package game

import "time"

// calendar_clock.go: the date and the time of day a card reads (S82 gap7 f265 and f267, #6479).
//
// A few Un cards ask the real calendar: "if it's December", "if today's date is May 6th", "the
// current hour". The owner's answer to Q11 was that real time is the SERVER's clock
// (wall_clock.go), so the calendar is the server clock too, read in UTC: one answer for every seat
// at a table whatever its members' time zones. A season is the meteorological season of the northern
// hemisphere (winter December to February, spring March to May, summer June to August, autumn
// September to November). The time source is wallNow, so a test sets the calendar with
// SetWallClockNowForTest. Nothing is stored: a card reads the calendar when its own clause is
// checked, and the snapshot carries no calendar.

// CalendarNowForEffect is the server clock in UTC: the instant a calendar clause is read.
func (g *Game) CalendarNowForEffect() time.Time { return wallNow().UTC() }

// CalendarHourTwelve is the hour of the day t in the twelve-hour system: 1 through 12, with the hour
// after midnight and the hour after noon both 12.
func CalendarHourTwelve(t time.Time) int {
	if h := t.Hour() % 12; h != 0 {
		return h
	}
	return 12
}

// CalendarSeason is the season t falls in, as a lower-case word: "winter", "spring", "summer" or
// "autumn" (meteorological, northern hemisphere).
func CalendarSeason(t time.Time) string {
	switch t.Month() {
	case time.December, time.January, time.February:
		return "winter"
	case time.March, time.April, time.May:
		return "spring"
	case time.June, time.July, time.August:
		return "summer"
	}
	return "autumn"
}
