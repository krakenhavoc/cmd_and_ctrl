package heuristic

// knapsack_bound.go keeps the heuristic's small knapsacks small when a
// game's numbers are not (#7047). losses, gangKills and
// castableManaWithin each solve a 0/1 knapsack with a table as long as
// a power or a mana budget. Bristly Bill doubling every creature's
// +1/+1 counters a few dozen times makes a creature with a power near
// 2^30, and the table for it asked for 8.6 GB in one allocation, which
// takes the whole server down with the seat.
//
// Two rules keep the answers exact and the tables bounded:
//
//   - A capacity past the sum of every item's cost buys nothing more:
//     every item already fits. So the table never needs to be longer
//     than that sum (knapsackCapacity).
//   - When even that sum is large (the blockers' toughness grew too),
//     the items are few, and the knapsack is solved by trying every
//     subset of them instead of by a table (maxSubsetItems).

// knapsackTableLimit is the longest knapsack table the heuristic
// builds. A capacity past it goes to the subset search.
const knapsackTableLimit = 1 << 12

// maxSubsetItems is the most items the subset search tries every
// subset of (2^16 subsets). With more items than that and a capacity
// past knapsackTableLimit, the table is cut at the limit: an estimate
// that understates the capacity, in a case no real board reaches.
const maxSubsetItems = 16

// knapsackCapacity is the capacity a knapsack table needs: capacity,
// or the sum of the costs that can be paid at all (a negative cost is
// an item that cannot be taken), whichever is smaller.
func knapsackCapacity(capacity int, costs []int) int {
	sum := 0
	for _, k := range costs {
		if k < 0 {
			continue
		}
		sum += k
		if sum >= capacity {
			return capacity
		}
	}
	return sum
}

// bestSubset is the 0/1 knapsack solved by trying every subset of at
// most maxSubsetItems items: the set of items, by index, whose values
// add up to the most with costs adding up to no more than capacity. A
// negative cost is an item that cannot be taken. Of two sets of equal
// value it keeps the one that leaves the later items out, as the
// tables' walk-back does, so either path picks the same set.
func bestSubset(costs []int, vals []float64, capacity int) []bool {
	n := len(costs)
	bestMask, bestVal := 0, 0.0
	for mask := 1; mask < 1<<n; mask++ {
		cost, val, ok := 0, 0.0, true
		for i := range n {
			if mask&(1<<i) == 0 {
				continue
			}
			if costs[i] < 0 {
				ok = false
				break
			}
			cost += costs[i]
			if cost > capacity {
				ok = false
				break
			}
			val += vals[i]
		}
		// Ascending masks: the first set of a value is the one with the
		// later items left out, so only a strictly better one replaces it.
		if ok && val > bestVal {
			bestMask, bestVal = mask, val
		}
	}
	out := make([]bool, n)
	for i := range n {
		out[i] = bestMask&(1<<i) != 0
	}
	return out
}
