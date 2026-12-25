package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// three_steps_copy_purpose_test.go — #8198 (bot118): Three Steps Ahead's
// copy bullet declares its pick a token copy (TargetPurpose.MakesTokenCopy,
// #7575), so the bot reads the legend rule on a copy of its own legend.
// Seed 11500105 round 5: the copy took the bot's commander Dragonlord
// Ojutai, and the legend rule put one of the two into the graveyard.
func TestThreeStepsAheadCopyBulletDeclaresTheCopy(t *testing.T) {
	spec, ok := effects.Lookup("282dfeaa-6243-4f92-838a-5cb54fa85184")
	if !ok || spec.Modes == nil || len(spec.Modes.Options) != 3 {
		t.Fatalf("Three Steps Ahead is not in the catalog with its three bullets")
	}
	for i, o := range spec.Modes.Options {
		var copies bool
		for _, e := range o.Purpose.Targets.List() {
			copies = copies || e.MakesTokenCopy && e.Slot == 0
		}
		if copies != (i == 1) {
			t.Errorf("bullet %d (%q) declares a token copy %v, want %v", i, o.Label, copies, i == 1)
		}
	}
}
