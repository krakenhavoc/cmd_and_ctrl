package heuristic

import "testing"

// #9994 part 1, judged129's window found again (bot394, seed 39410100 game
// 1, round 9, wide table, every seat with LootSkipsDeclinedCasts off): Lord
// Windgrace at 7 loyalty in its owner's postcombat main, Three Visits alone
// in hand with its cast declined. With the charge for "a card it can cast
// first" the +2 priced +0.00, level with passing, and the walker idled all
// turn. The window is strength position
// loyalty-plus-declined-cast-f3ac7758-1845-s0.
func TestAWalkerIsNotLeftIdleBehindADeclinedCastPosition9994(t *testing.T) {
	const plus = "Lord Windgrace: +2: Discard a card, then draw a card. If a land card is discarded this way, draw an additional card."
	in := loadTestdataInput(t, "../suite/testdata/strength/loyalty-plus-declined-cast-f3ac7758-1845-s0.json.gz")
	if got := decideLabel(t, DefaultConfig(), in); got != plus {
		t.Errorf("switch on: chose %q, want Windgrace's +2", got)
	}
	off := DefaultConfig()
	off.LootSkipsDeclinedCasts = false
	if got := decideLabel(t, off, in); got == plus {
		t.Errorf("switch off: chose the +2, want the logged pass (the position no longer pins the switch)")
	}
}
