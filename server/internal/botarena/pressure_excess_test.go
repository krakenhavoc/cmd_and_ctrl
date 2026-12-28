package botarena

import (
	"math"
	"strings"
	"testing"
)

// pressure_excess_test.go is the #7943 excess and its even split.

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// excessTurn is a turn of round `round` with the given lives and the
// harm source s dealt each victim.
func excessTurn(round int, life []int, harm map[[2]int]int) PressureTurn {
	t := pressureTurn(round, round, []float64{1, 1, 1, 1}, []float64{1, 1, 1, 1})
	t.Life = life
	for k, v := range harm {
		t.Damage[k[0]][k[1]] = v
	}
	return t
}

// A table where every seat splits its harm evenly reads no targeting,
// but the watched seat that deals nothing still shows an excess: it is
// hit by three seats, the others by two.
func TestExcessOfAnEvenTableIsAllStructure(t *testing.T) {
	// Position 0 is watched and deals nothing; 1, 2 and 3 deal 2 to
	// every opponent each round.
	even := map[[2]int]int{}
	for s := 1; s < 4; s++ {
		for d := 0; d < 4; d++ {
			if d != s {
				even[[2]int{s, d}] = 2
			}
		}
	}
	turns := []PressureTurn{
		excessTurn(1, []int{40, 40, 40, 40}, even),
		excessTurn(2, []int{34, 36, 36, 36}, even),
	}
	rs := excessRounds(turns, 0, []int{28, 32, 32, 32})
	if len(rs) != 2 {
		t.Fatalf("rounds = %d", len(rs))
	}
	for i, r := range rs {
		// Watched loses 6, the others 4: excess 2, all of it even.
		if !near(r.lostW, 6) || !near(r.lostO, 4) || !near(r.harm, 2) || !near(r.even, 2) || r.falls {
			t.Fatalf("round %d = %+v", i+1, r)
		}
	}
	all := summarizeExcess(rs)[0]
	if all.Rounds != 2 || !near(all.Excess, 2) || !near(all.Targeting, 0) || !near(all.Even, 2) {
		t.Fatalf("summary = %+v", all)
	}
}

// When every source sends its harm at the watched seat, the targeting
// column carries it; the round in which the watched seat falls is
// counted under "a seat falls", and its overkill is capped at its life.
func TestExcessSplitsTargetingFromStructureAndFalls(t *testing.T) {
	pile := map[[2]int]int{{1, 0}: 6, {2, 0}: 6, {3, 0}: 6}
	turns := []PressureTurn{
		excessTurn(1, []int{40, 40, 40, 40}, pile),
		excessTurn(2, []int{22, 40, 40, 40}, map[[2]int]int{{1, 0}: 30}),
	}
	rs := excessRounds(turns, 0, []int{-8, 40, 40, 40})
	if len(rs) != 2 {
		t.Fatalf("rounds = %d", len(rs))
	}
	// Round 1: harm 18 at watched, 0 elsewhere → 18. Even: each source's
	// 6 over three opponents → 2 each; watched 6, the others 4 → 2.
	if r := rs[0]; !near(r.harm, 18) || !near(r.even, 2) || !near(r.lostW, 18) || r.falls {
		t.Fatalf("round 1 = %+v", r)
	}
	// Round 2: 30 harm capped at 22 life; the seat falls.
	if r := rs[1]; !near(r.harm, 22) || !near(r.lostW, 22) || !r.falls {
		t.Fatalf("round 2 = %+v", r)
	}
	ex := summarizeExcess(rs)
	if ex[1].Rounds != 1 || !near(ex[1].Targeting, 16) || ex[2].Rounds != 1 {
		t.Fatalf("split = %+v", ex)
	}
	md := PressureMarkdown(PressureSummary{Games: 1, Excess: ex})
	if !strings.Contains(md, "| no seat falls | 1 | 18.00 / 0.00 | +18.00 ± 0.00 | +18.00 | +2.00 | +16.00 ± 0.00 |") {
		t.Fatalf("markdown:\n%s", md)
	}
}

// A round that starts with a seat already out is not counted.
func TestExcessSkipsRoundsWithASeatOut(t *testing.T) {
	turns := []PressureTurn{excessTurn(1, []int{0, 40, 40, 40}, nil)}
	if rs := excessRounds(turns, 0, []int{0, 40, 40, 40}); len(rs) != 0 {
		t.Fatalf("rounds = %+v", rs)
	}
}
