package game

// calendar_hour_watch.go: DependsOnCalendarHour's invalidation (S82 gap7 f267, #6479). Elvish House
// Party's power and toughness read the hour of the day on the server clock (calendar_clock.go), which
// moves with no game event, so a cached layer pass goes stale when the hour changes. A pass that finds
// a static declaring the flag on the battlefield records the hour it read; the staleness check
// (RecomputeLayersIfStaleLocked and ReadSnapshot) compares that with the clock now and bumps the layer
// version when they differ. A table with no such static records nothing and compares nothing, which
// is the flags' opt-in contract.

// calendarHourStaticIsLiveLocked is libraryTopStaticIsLiveLocked for the clock.
func calendarHourStaticIsLiveLocked(g *Game) bool {
	return staticOnBattlefieldLocked(g, func(ab StaticAbility) bool { return ab.DependsOnCalendarHour })
}

// armCalendarHourWatchLocked records the hour the pass that just ran read, or clears the watch when
// nothing on the battlefield reads it. Called at the end of every recompute.
//
// Caller must hold g.mu in write mode.
func (g *Game) armCalendarHourWatchLocked() {
	if !calendarHourStaticIsLiveLocked(g) {
		g.calendarHourWatch = 0
		return
	}
	g.calendarHourWatch = CalendarHourTwelve(g.CalendarNowForEffect())
}

// calendarHourMovedLocked reports whether the hour has changed since the last pass, and bumps the
// layer version when it has, so every reader keyed on the version sees the change too. False, after
// one test, at a table with no watch.
//
// Safe under the read lock: it reads the clock, and the bump is an atomic add.
func (g *Game) calendarHourMovedLocked() bool {
	if g.calendarHourWatch == 0 {
		return false
	}
	moved := CalendarHourTwelve(g.CalendarNowForEffect()) != g.calendarHourWatch
	if moved && g.layerVersion.Load() == g.lastResolvedVersion.Load() {
		g.layerVersion.Add(1)
	}
	return moved
}
