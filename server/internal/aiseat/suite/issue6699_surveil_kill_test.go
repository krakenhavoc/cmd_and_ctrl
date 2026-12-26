package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestReturnSeesSurveilKill6699 pins #6699's judged-56f79285-2100-s3:
// at 1 life in its end step, Mirko, Obsessive Theorist returns Whispering
// Snitch, whose first surveil each turn pings heuristic1 (at 1) out once
// Tocasia's Dig Site surveils, not H.E.R.B.I.E. The frozen view predated
// the declarations the price reads. bot186 stamped them on additively, as
// the live cards send them: Snitch's row (fires you_surveil,
// damage_each_opponent 1, life_gain 1), Dig Site's surveil 1, and Mirko's
// two rows. With Config.ReturnSeesSurveilKill off the bot returns
// H.E.R.B.I.E. again.
func TestReturnSeesSurveilKill6699(t *testing.T) {
	pos := loadIDs(t, "judged-56f79285-2100-s3")
	if len(pos) != 1 {
		t.Fatalf("found %d positions", len(pos))
	}
	if r := Run(context.Background(), pos, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.ReturnSeesSurveilKill = false
	if r := Run(context.Background(), pos, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("agrees with ReturnSeesSurveilKill off too; the switch is not what fixes it")
	}
}
