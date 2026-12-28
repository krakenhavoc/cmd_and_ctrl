package legal

import (
	"fmt"
	"reflect"
	"testing"
)

// refTriggerOrders is triggerOrders as it was before #9310: built with
// every repeat, then deduplicated by formatting each order.
func refTriggerOrders(n int) [][]int {
	if n <= 3 {
		return permutations(n)
	}
	out := canonicalOrders(n)
	for i := 0; i < n; i++ {
		first := []int{i}
		var last []int
		for j := 0; j < n; j++ {
			if j != i {
				first = append(first, j)
				last = append(last, j)
			}
		}
		out = append(out, first, append(last, i))
	}
	seen := map[string]bool{}
	uniq := out[:0]
	for _, o := range out {
		k := fmt.Sprint(o)
		if !seen[k] {
			seen[k] = true
			uniq = append(uniq, o)
		}
	}
	return uniq
}

func TestTriggerOrdersMatchTheDeduplicatedList(t *testing.T) {
	for n := 0; n <= 64; n++ {
		got, want := triggerOrders(n), refTriggerOrders(n)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("n=%d: %v, want %v", n, got, want)
		}
		if c := triggerOrderCount(n); c != len(want) {
			t.Fatalf("n=%d: count %d, want %d", n, c, len(want))
		}
		// The fold offers the first order, the collected one.
		if n > 0 && !reflect.DeepEqual(canonicalOrders(n)[0], want[0]) {
			t.Fatalf("n=%d: the first order is %v, not the collected %v", n, want[0], canonicalOrders(n)[0])
		}
	}
}
