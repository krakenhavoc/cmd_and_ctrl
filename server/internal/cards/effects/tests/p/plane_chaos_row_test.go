package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8337: a plane's chaos row is marked (game.AbilityRow.Chaos), read off
// the events the row watches, so the bot can tell it from the plane's
// other rows.
func TestPlaneChaosRowIsMarked(t *testing.T) {
	for _, tc := range []struct {
		plane  string
		oracle string
		chaos  string
	}{
		{"Academy at Tolaria West", PlaneAcademyAtTolariaWest.Oracle, "Discard your hand"},
		{"Astral Arena", PlaneAstralArena.Oracle, "2 damage to each creature"},
	} {
		rows := game.AbilityRowsOf(game.Card{InstanceID: uuid.New(), OracleID: tc.oracle, Name: tc.plane})
		marked := 0
		for _, r := range rows {
			if !r.Chaos {
				continue
			}
			marked++
			if r.Label != tc.chaos {
				t.Errorf("%s: the chaos mark is on %q, want %q", tc.plane, r.Label, tc.chaos)
			}
		}
		if marked != 1 || len(rows) < 2 {
			t.Errorf("%s: %d of %d rows marked chaos, want 1 of at least 2", tc.plane, marked, len(rows))
		}
	}
}
