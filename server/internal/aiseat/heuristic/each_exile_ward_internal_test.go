package heuristic

import (
	"strings"
	"testing"
)

// each_exile_ward_internal_test.go is Config.EachExileWaitsForWard (#9971):
// seed 8030010 turn 5 (data152). An opponent's Bronzebeak Foragers trigger
// targets the bot's Felix Five-Boots, to exile it "until this creature
// leaves the battlefield", and Felix's ward {2} trigger is above it. The bot
// holds Reality Shift and, from exile, Stroke of Midnight, with the mana for
// one of them.
//
// The #9182 read of an each-opponent exile did not wait for the ward, as
// DoomWaitsForWard has the rest of the doom read do, so salvagesDoomed took
// Felix as lost and priced Reality Shift at its own Felix at the face-down
// 2/2 alone (+1.70). The bot exiled its 5/4 for good.
func TestNoSelfExileOutOfAnExileTheBotCanUndo(t *testing.T) {
	const selfExile = "Cast Reality Shift targeting Felix Five-Boots"
	in := loadWindow(t, "9971-reality-shift-at-felix")
	if got := decideLabel(t, DefaultConfig(), in); strings.HasSuffix(got, "targeting Felix Five-Boots") {
		t.Errorf("chose %q: it exiles its own Felix while its ward may still counter the Foragers' trigger", got)
	}
	off := DefaultConfig()
	off.EachExileWaitsForWard = false
	if got := decideLabel(t, off, in); got != selfExile {
		t.Errorf("switch off: chose %q, want %q as before", got, selfExile)
	}
	if BaselineConfig().EachExileWaitsForWard {
		t.Fatal("the baseline must read the exile as coming, as before")
	}
	// With the ward gone (paid), the trigger exiles Felix: the switch
	// changes nothing.
	items := in.View.StackItems[:0]
	for _, it := range in.View.StackItems {
		if it.CountersItem == "" {
			items = append(items, it)
		}
	}
	in.View.StackItems = items
	if on, was := decideLabel(t, DefaultConfig(), in), decideLabel(t, off, in); on != was {
		t.Errorf("no ward: chose %q, want %q as with the switch off", on, was)
	}
}
