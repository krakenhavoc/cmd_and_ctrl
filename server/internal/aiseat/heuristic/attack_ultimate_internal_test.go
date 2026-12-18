package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func loyaltyRow(cost int) protocol.ActivatedAbilityView {
	c := cost
	return protocol.ActivatedAbilityView{LoyaltyCost: &c}
}

// Lord Windgrace (enters with 5; +2, −3, −11): two turns from its
// ultimate on 7, one on 9, and four damage puts it back two turns.
func TestUltimateDelay(t *testing.T) {
	w := &protocol.CardView{StartingLoyalty: 5, ActivatedAbilities: []protocol.ActivatedAbilityView{loyaltyRow(2), loyaltyRow(-3), loyaltyRow(-11)}}
	for _, tc := range []struct{ left, power, turns, delay int }{
		{7, 4, 2, 2},
		{9, 4, 1, 2},
		{11, 1, 0, 1},
		{3, 4, 4, 0},  // far from it: no urgency
		{9, 10, 1, 2}, // dead
	} {
		if n, ok := turnsToUltimate(w, tc.left); !ok || n != tc.turns {
			t.Errorf("loyalty %d: %d turns to the ultimate (ok %v), want %d", tc.left, n, ok, tc.turns)
		}
		if d := ultimateDelay(w, tc.left, tc.power); d != tc.delay {
			t.Errorf("loyalty %d, %d damage: put back %d turns, want %d", tc.left, tc.power, d, tc.delay)
		}
	}
	// No ability beyond what it enters with: no ultimate to fear.
	small := &protocol.CardView{StartingLoyalty: 4, ActivatedAbilities: []protocol.ActivatedAbilityView{loyaltyRow(1), loyaltyRow(-3)}}
	if _, ok := turnsToUltimate(small, 4); ok {
		t.Error("a −3 on a walker that enters with 4 is not an ultimate")
	}
}
