package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestTakeKeepsExpiringCast8315 is judged81's Commander's Sphere (seed
// 8181100, round 7, precombat main): five mana, Nevinyrral's Disk in hand
// and the Sphere in exile until the end of the turn
// (judged-94ab2900-1205-s1). Today's heuristic casts the Sphere; with
// TakeKeepsExpiringCast off it casts the Disk, as it did on develop, and
// the Sphere leaves with the turn.
func TestTakeKeepsExpiringCast8315(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	const id = "judged-94ab2900-1205-s1"
	pos, ok := byID[id]
	if !ok {
		t.Fatalf("%s is not in %s", id, strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
		}
	}
	off := heuristic.DefaultConfig()
	off.TakeKeepsExpiringCast = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with TakeKeepsExpiringCast off it still chose %q (%s)", id, r.Label, r.Reason)
		}
	}
}
