package heuristic

import "testing"

// One land drop is priced once however many members find a land for it
// (#7632, searched_land_drop.go).
func TestOneLandDropIsCountedOnce(t *testing.T) {
	cands := []*planCandidate{
		{fillsDrop: true, dropValue: 0.5},
		{fillsDrop: true, dropValue: 0.8},
		{dropValue: 9},
	}
	for mask, want := range map[uint]struct {
		value  float64
		amount int
	}{0b001: {}, 0b101: {}, 0b100: {}, 0b011: {0.5, 1}, 0b111: {0.5, 1}} {
		if v, n := oneLandDrop(cands, mask); v != want.value || n != want.amount {
			t.Errorf("mask %03b: %+.2f and %d, want %+.2f and %d", mask, v, n, want.value, want.amount)
		}
	}
}
