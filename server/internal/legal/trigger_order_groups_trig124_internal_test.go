package legal

import (
	"slices"
	"strings"
	"testing"
)

// #9519: the row-level orders are permutations, none repeated, the
// collected order first, at most 2k+2 of them, each row's triggers
// together in collected order except in the reverse.
func TestRowOrdersArePermutationsWithoutRepeats(t *testing.T) {
	for _, of := range [][]int{
		{0, 1, 0, 1, 2},
		{0, 0, 0, 1},
		{0, 1, 2, 3, 0, 1, 2, 3, 0, 1, 2, 3},
		{0, 0, 1, 1},
	} {
		k := slices.Max(of) + 1
		gr := &triggerOrderGroups{of: of, names: make([]string, k), sizes: make([]int, k)}
		for r := range k {
			gr.names[r] = string(rune('A' + r))
		}
		for _, r := range of {
			gr.sizes[r]++
		}
		orders, labels := gr.orders("Order")
		if len(orders) != len(labels) || len(orders) > 2*k+2 {
			t.Fatalf("%v: %d orders, %d labels, want at most %d", of, len(orders), len(labels), 2*k+2)
		}
		if !slices.Equal(orders[0], []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}[:len(of)]) {
			t.Errorf("%v: first order %v, want the collected one", of, orders[0])
		}
		for i, o := range orders {
			s := slices.Clone(o)
			slices.Sort(s)
			for j := range s {
				if s[j] != j {
					t.Fatalf("%v: order %v is not a permutation", of, o)
				}
			}
			for j := range i {
				if slices.Equal(orders[j], o) {
					t.Errorf("%v: order %v offered twice", of, o)
				}
			}
		}
		if got := gr.runLabel("Order", orders[0]); !strings.HasPrefix(got, "Order: resolve A") {
			t.Errorf("run label %q", got)
		}
	}
}
