package heuristic

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// knapsack_bound_test.go is #7047: a doubled-counters board made a
// creature with a power near 2^30, and losses sized its knapsack table
// by that power (8.6 GB in one allocation, the server killed with it).

const hugePower = 1 << 30

// allocatedBy is the bytes f allocates.
func allocatedBy(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

const smallAlloc = 1 << 20

func TestLossesWithAHugeAttackerStaySmall(t *testing.T) {
	st := &state{w: DefaultWeights()}
	ids := func(cs []*protocol.CardView) []string {
		var out []string
		for _, c := range cs {
			out = append(out, c.InstanceID)
		}
		return out
	}
	t.Run("ordinary blockers: the table is as long as their toughness", func(t *testing.T) {
		atk := named(body(hugePower, hugePower, "trample"), "a")
		blockers := []*protocol.CardView{named(body(4, 4), "o1"), named(body(2, 2), "b"), named(body(0, 1, "indestructible"), "i")}
		var got []string
		if n := allocatedBy(func() { got = ids(st.losses(atk, blockers)) }); n > smallAlloc {
			t.Fatalf("losses allocated %d bytes", n)
		}
		if !slices.Equal(got, []string{"o1", "b"}) {
			t.Fatalf("losses = %v, want both killable blockers", got)
		}
	})
	t.Run("huge blockers too: the subset search", func(t *testing.T) {
		atk := named(body(hugePower, hugePower), "a")
		blockers := []*protocol.CardView{
			named(body(1, hugePower/2), "h1"),
			named(body(1, hugePower/2), "h2"),
			named(body(9, hugePower/2), "h3"),
		}
		var got []string
		if n := allocatedBy(func() { got = ids(st.losses(atk, blockers)) }); n > smallAlloc {
			t.Fatalf("losses allocated %d bytes", n)
		}
		// Two of the three fit in the power; the most value is the
		// 9-power one and the first of the others.
		if !slices.Equal(got, []string{"h1", "h3"}) {
			t.Fatalf("losses = %v, want [h1 h3]", got)
		}
	})
}

func TestGangKillsAHugeFirstStrikerStaySmall(t *testing.T) {
	atk := body(hugePower, 5, "first strike")
	blockers := []*protocol.CardView{body(3, 3), body(3, hugePower)}
	var got bool
	if n := allocatedBy(func() { got = gangKills(atk, blockers) }); n > smallAlloc {
		t.Fatalf("gangKills allocated %d bytes", n)
	}
	// It kills the 3/3 first; the huge one's 3 does not finish a */5.
	if got {
		t.Fatal("gangKills = true; the first striker kills the 3/3 first and survives the other's 3")
	}
	blockers = []*protocol.CardView{body(3, hugePower), body(3, hugePower)}
	if n := allocatedBy(func() { got = gangKills(atk, blockers) }); n > smallAlloc {
		t.Fatalf("gangKills allocated %d bytes", n)
	}
	// It kills one of the two huge ones first (2^30 ≥ their toughness)
	// and takes 3 from the other: it survives.
	if got {
		t.Fatal("gangKills = true; one huge blocker dies first and the other deals 3 to a */5")
	}
}

func TestCastableManaWithinAHugeBudget(t *testing.T) {
	st := &state{seat: &protocol.PlayerView{Hand: protocol.ZoneView{Cards: []protocol.CardView{
		{Name: "Two", TypeLine: "Sorcery", ManaCost: "{1}{U}"},
		{Name: "Five", TypeLine: "Creature", ManaCost: "{3}{G}{G}"},
		{Name: "Land", TypeLine: "Basic Land — Island"},
	}}}}
	var got int
	if n := allocatedBy(func() { got = st.castableManaWithin(hugePower) }); n > smallAlloc {
		t.Fatalf("castableManaWithin allocated %d bytes", n)
	}
	if got != 7 {
		t.Fatalf("castableManaWithin(2^30) = %d, want 7", got)
	}
	if got := st.castableManaWithin(6); got != 5 {
		t.Fatalf("castableManaWithin(6) = %d, want 5", got)
	}
}

// TestBestSubsetPicksWhatTheTablePicks: on random small knapsacks, the
// subset search and losses' table choose the same set, ties included.
func TestBestSubsetPicksWhatTheTablePicks(t *testing.T) {
	r := rand.New(rand.NewPCG(7047, 1))
	for range 2000 {
		n := 1 + r.IntN(6)
		costs := make([]int, n)
		vals := make([]float64, n)
		for i := range n {
			costs[i] = r.IntN(7) - 1     // -1 cannot be taken
			vals[i] = float64(r.IntN(4)) // small values, so ties are common
		}
		capacity := r.IntN(15)
		want := tableSubset(costs, vals, capacity)
		if got := bestSubset(costs, vals, capacity); !slices.Equal(got, want) {
			t.Fatalf("costs %v vals %v capacity %d: subset search %v, table %v", costs, vals, capacity, got, want)
		}
		if k := knapsackCapacity(capacity, costs); k < capacity {
			if got := tableSubset(costs, vals, k); !slices.Equal(got, want) {
				t.Fatalf("costs %v vals %v: the table at capacity %d picks %v, at %d %v", costs, vals, k, got, capacity, want)
			}
		}
	}
}

// tableSubset is losses' table and walk-back, over plain numbers.
func tableSubset(costs []int, vals []float64, capacity int) []bool {
	n := len(costs)
	best := make([][]float64, n+1)
	best[0] = make([]float64, capacity+1)
	for i := 1; i <= n; i++ {
		best[i] = make([]float64, capacity+1)
		for c := 0; c <= capacity; c++ {
			best[i][c] = best[i-1][c]
			if k := costs[i-1]; k >= 0 && k <= c {
				if with := best[i-1][c-k] + vals[i-1]; with > best[i][c] {
					best[i][c] = with
				}
			}
		}
	}
	out := make([]bool, n)
	c := capacity
	for i := n; i >= 1; i-- {
		if best[i][c] != best[i-1][c] {
			out[i-1] = true
			c -= costs[i-1]
		}
	}
	return out
}
