package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestZeroXDamageWithNoCountersPasses is #3615 judged40's
// judged-24e92ca6-1324-s0: Arcbound Javelineer has no +1/+1 counter
// left, so "{T}, Remove X +1/+1 counters: X damage to target attacking or
// blocking creature" can only deal 0. The bot passes. Off, it pings Bola
// Slinger, as before.
func TestZeroXDamageWithNoCountersPasses(t *testing.T) {
	in := loadStrengthInput(t, "judged-24e92ca6-1324-s0")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := pick(DefaultConfig()); got != "Pass priority" {
		t.Errorf("chose %q, want the pass", got)
	}
	off := DefaultConfig()
	off.ZeroXDamageIsEmpty = false
	if got := pick(off); !strings.HasPrefix(got, "Arcbound Javelineer:") {
		t.Errorf("switch off: chose %q, want the Javelineer ping, as before", got)
	}
}

// TestZeroXDamageOnlyReadsTheCounters: the same row with a counter on
// its source is not empty, nor is a row that does more than X damage.
func TestZeroXDamageOnlyReadsTheCounters(t *testing.T) {
	targets := []protocol.TargetPurposeView{{Slot: 0, DamageIsX: true}}
	row := &protocol.ActivatedAbilityView{
		CounterCostSelf: true, CounterCostVariable: true, CounterCostKind: "+1/+1",
		Purpose: &protocol.PurposeView{Targets: &targets},
	}
	bare := &protocol.CardView{Name: "Arcbound Javelineer"}
	if !zeroXDamageOnly(bare, row) {
		t.Error("no counters: want the row read as X = 0 damage")
	}
	held := &protocol.CardView{Name: "Arcbound Javelineer", Counters: map[string]int{"+1/+1": 2}}
	if zeroXDamageOnly(held, row) {
		t.Error("two counters: the row deals up to 2, not 0")
	}
	more := []protocol.TargetPurposeView{{Slot: 0, DamageIsX: true, Exiles: true}}
	row2 := *row
	row2.Purpose = &protocol.PurposeView{Targets: &more}
	if zeroXDamageOnly(bare, &row2) {
		t.Error("a row that also exiles is not empty at X = 0")
	}
}
