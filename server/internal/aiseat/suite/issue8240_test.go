package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestCrewCountsAttackTriggers8240 is judged77's Rolling Hamsphere (seed
// 7777304, round 7, beginning of combat): Squirrel Mob can crew it, and
// its attack makes three 1/1 Hamsters and deals X damage
// (judged-5159682b-1255-s2). Today's heuristic crews; with
// CrewCountsAttackTriggers off the crew is the Vehicle's attack alone and
// the bot passes, as it did on develop.
func TestCrewCountsAttackTriggers8240(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	const id = "judged-5159682b-1255-s2"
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
	off.CrewCountsAttackTriggers = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with CrewCountsAttackTriggers off it still chose %q (%s)", id, r.Label, r.Reason)
		}
	}
}
