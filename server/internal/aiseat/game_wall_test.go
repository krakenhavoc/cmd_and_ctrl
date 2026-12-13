package aiseat_test

import (
	"testing"
	"time"
)

// The nightly's bot-games job builds this package with -race, and a
// whole game there costs about ten times what it costs without. Every
// whole-game test's wall clock is a budget for the GAME, so the
// harness, not each caller, owns the -race allowance (gameWall). Seed
// 7354's free table ran out of a flat 120s at turn 18 of 20 on the
// 2026-12-13 nightly; this pins the rule that stopped it.
func TestGameWallScalesUnderRace(t *testing.T) {
	const budget = 120 * time.Second
	cases := []struct {
		name string
		race bool
		env  time.Duration
		want time.Duration
	}{
		{"plain build keeps the caller's budget", false, 0, budget},
		{"-race gives the game three times as long", true, 0, 3 * budget},
		{"AISEAT_WALLCLOCK raises a plain budget", false, 300 * time.Second, 300 * time.Second},
		{"AISEAT_WALLCLOCK below the -race budget does not cut it", true, 300 * time.Second, 3 * budget},
		{"AISEAT_WALLCLOCK above the -race budget raises it", true, 600 * time.Second, 600 * time.Second},
		{"AISEAT_WALLCLOCK never cuts a plain budget", false, 30 * time.Second, budget},
	}
	for _, c := range cases {
		if got := gameWall(budget, c.race, c.env); got != c.want {
			t.Errorf("%s: gameWall(%s, race=%v, env=%s) = %s, want %s",
				c.name, budget, c.race, c.env, got, c.want)
		}
	}
	// The detector costs ~10x per move. Anything under 3x puts the
	// 120s tables back on the line the nightly fell off.
	if raceWallFactor < 3 {
		t.Errorf("raceWallFactor = %d; seed 7354 needs ~135s of a 120s budget under -race on a CI runner", raceWallFactor)
	}
}
