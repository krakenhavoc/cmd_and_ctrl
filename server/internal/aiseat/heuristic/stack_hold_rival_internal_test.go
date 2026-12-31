package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// rivalStackWindow is look50's seed 505001307, round 6, seq 978 (#10393):
// izzet-spellslinger holds its overloaded Cyclonic Rift in
// atraxa-superfriends' precombat main, while atraxa's The Eternal
// Wanderer +1 on the stack targets gruul-counters' Benevolent Hydra.
func rivalStackWindow(t *testing.T) aiseat.Input {
	t.Helper()
	in := loadWindow(t, "look50-rift-rival-stack")
	if len(in.View.StackItems) != 1 || len(in.View.StackItems[0].Targets) != 1 {
		t.Fatalf("stack: %+v", in.View.StackItems)
	}
	return in
}

// On develop the overload went at once, and with it held the single
// Rift went at the Hydra: both rescued gruul's creature from atraxa.
func TestARivalsStackItemDoesNotReleaseHeldRemoval(t *testing.T) {
	if got := decideLabel(t, DefaultConfig(), rivalStackWindow(t)); got != "Pass priority" {
		t.Errorf("chose %q, want the Rift held for the end step before izzet's turn", got)
	}
}

// The same +1 aimed at the item controller's own permanent is the
// blowout #6691's release is for, and a rival's steal is stopped too.
func TestAnOwnTargetOrAStealStillReleasesHeldRemoval(t *testing.T) {
	in := rivalStackWindow(t)
	it := &in.View.StackItems[0]
	for _, c := range in.View.Battlefield.Cards {
		if c.Controller == it.Controller && c.Name == "Atraxa, Praetors' Voice" {
			it.Targets[0].ID = c.InstanceID
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); got != riftOverload {
		t.Errorf("item at its own Atraxa: chose %q, want %q", got, riftOverload)
	}

	in = rivalStackWindow(t)
	it = &in.View.StackItems[0]
	it.Label = "Gain control of target artifact or creature."
	it.AbilityText = it.Label
	if got := decideLabel(t, DefaultConfig(), in); got == "Pass priority" {
		t.Errorf("a rival's steal: chose %q, want the Rift cast", got)
	}

	// With #6691's switch off, any opponent's item releases it as before.
	off := DefaultConfig()
	off.HoldRemovalThroughStack = false
	if got := decideLabel(t, off, rivalStackWindow(t)); got == "Pass priority" {
		t.Errorf("switch off: chose %q, want the Rift cast", got)
	}
}
