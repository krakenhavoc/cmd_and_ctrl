package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestCouldBlockReadsBlockerBars pins each kind of CardView.CantBeBlockedBy
// row (#7550) at its bound, and that a row couldBlock can't read bars
// nothing.
func TestCouldBlockReadsBlockerBars(t *testing.T) {
	n := func(i int) *int { return &i }
	for _, tc := range []struct {
		name  string
		rows  []protocol.BlockerBarView
		power int // the blocker's; the attacker's is 3
		neg   int
		want  bool
	}{
		{"no rule", nil, 1, 0, true},
		{"at most, on the bound", []protocol.BlockerBarView{{Kind: "power_at_most", Amount: n(2)}}, 2, 0, false},
		{"at most, above", []protocol.BlockerBarView{{Kind: "power_at_most", Amount: n(2)}}, 3, 0, true},
		{"at most 0, power 0", []protocol.BlockerBarView{{Kind: "power_at_most", Amount: n(0)}}, 0, 0, false},
		{"at least 0, negative power", []protocol.BlockerBarView{{Kind: "power_at_least", Amount: n(0)}}, 0, -1, true},
		{"at least, on the bound", []protocol.BlockerBarView{{Kind: "power_at_least", Amount: n(3)}}, 3, 0, false},
		{"at least, below", []protocol.BlockerBarView{{Kind: "power_at_least", Amount: n(3)}}, 2, 0, true},
		{"greater than own, equal", []protocol.BlockerBarView{{Kind: "power_greater_than_own"}}, 3, 0, true},
		{"greater than own, greater", []protocol.BlockerBarView{{Kind: "power_greater_than_own"}}, 4, 0, false},
		{"less than own, equal", []protocol.BlockerBarView{{Kind: "power_less_than_own"}}, 3, 0, true},
		{"less than own, less", []protocol.BlockerBarView{{Kind: "power_less_than_own"}}, 2, 0, false},
		{"second row bars", []protocol.BlockerBarView{{Kind: "power_at_least", Amount: n(5)}, {Kind: "power_at_most", Amount: n(2)}}, 1, 0, false},
		{"unknown kind", []protocol.BlockerBarView{{Kind: "colour", Amount: n(9)}}, 1, 0, true},
		{"missing amount", []protocol.BlockerBarView{{Kind: "power_at_most"}}, 1, 0, true},
	} {
		atk := &protocol.CardView{Power: 3, Toughness: 3, CantBeBlockedBy: tc.rows}
		blk := &protocol.CardView{Power: tc.power, NegativePower: tc.neg, Toughness: 1}
		if got := couldBlock(&state{blockerBars: true}, "", atk, blk); got != tc.want {
			t.Errorf("%s: couldBlock = %v, want %v", tc.name, got, tc.want)
		}
		if !couldBlock(&state{}, "", atk, blk) {
			t.Errorf("%s: switch off: couldBlock = false, want true", tc.name)
		}
	}
}
