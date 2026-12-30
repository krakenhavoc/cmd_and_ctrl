package heuristic

import "testing"

func TestRetaliationFade(t *testing.T) {
	for _, tc := range []struct {
		now, hit, round int
		want            float64
	}{
		{4, 3, 4, 1}, {7, 3, 4, 1}, {8, 3, 4, 0.75}, {9, 3, 4, 0.5}, {11, 3, 4, 0}, {20, 3, 4, 0},
		{5, 3, 2, 1}, {6, 3, 2, 0.5}, {7, 3, 2, 0},
		{4, 0, 4, 0}, {2, 3, 4, 0}, {4, 3, 0, 0},
	} {
		if got := retaliationFade(tc.now, tc.hit, tc.round); got != tc.want {
			t.Errorf("retaliationFade(%d, %d, %d) = %v, want %v", tc.now, tc.hit, tc.round, got, tc.want)
		}
	}
}
