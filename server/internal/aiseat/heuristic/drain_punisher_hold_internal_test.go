package heuristic

import (
	"context"
	"strings"
	"testing"
)

// drain_punisher_hold_internal_test.go is Config.DrainReleasesHold
// (#10375) on its window: seed 38810303, round 8, seq 1457, a Woe Strider
// loop into Cruel Celebrant, Elas il-Kor and Bastion of Remembrance.

const drainLoopWindow = "judged-drain-loop-rift-s3"

func drainWindowLabel(t *testing.T, p *Policy, id string, strip bool) string {
	t.Helper()
	in := loadStrengthWindow(t, id)
	if strip {
		in.View.StackItems = nil
	}
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if d.Index < 0 || d.Index >= len(in.Moves) {
		return "decline"
	}
	return in.Moves[d.Index].Label
}

func TestHeldRiftGoesAtTheDrainLoopsOutlet(t *testing.T) {
	if got := drainWindowLabel(t, New(), drainLoopWindow, false); got != "Cast Cyclonic Rift targeting Woe Strider" {
		t.Errorf("with the loop on the stack the bot chose %q, want Rift at Woe Strider", got)
	}
	off := DefaultConfig()
	off.DrainReleasesHold = false
	if got := drainWindowLabel(t, NewWithConfig(off), drainLoopWindow, false); got != "Pass priority" {
		t.Errorf("with the switch off the bot chose %q, want the old hold", got)
	}
}

// The guard: with no drain trigger on the stack the hold stands.
func TestRiftStaysHeldWithNoDrainOnTheStack(t *testing.T) {
	if got := drainWindowLabel(t, New(), drainLoopWindow, true); strings.HasPrefix(got, "Cast Cyclonic Rift") {
		t.Errorf("with an empty stack the bot chose %q, want the hold", got)
	}
}
