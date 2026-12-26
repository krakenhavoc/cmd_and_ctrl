package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestWitnessReturnsRemoval6699 pins #6699's judged-e713e487-1319-s2:
// Eternal Witness takes back Pongify, which kills the 7/7 Squirrel Mob,
// over a Bane of Progress with nothing worth destroying. Its frozen view
// predated Eternal Witness's declarations (enters_returns_to_hand, and the
// trigger's to_hand target purpose); bot163 stamped them on, as the live
// view sends them. With Config.ReturnRemovalToHand off, Pongify is priced
// flat and the bot returns Bane of Progress again.
func TestWitnessReturnsRemoval6699(t *testing.T) {
	pos := loadIDs(t, "judged-e713e487-1319-s2")
	if len(pos) != 1 {
		t.Fatalf("found %d positions", len(pos))
	}
	if r := Run(context.Background(), pos, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.ReturnRemovalToHand = false
	if r := Run(context.Background(), pos, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("agrees with ReturnRemovalToHand off too; the switch is not what fixes it")
	}
}
