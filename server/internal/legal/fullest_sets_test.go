package legal_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// fullest_sets_test.go — #6716. Lord Windgrace's −11 ("Destroy up to six
// target nonland permanents") over a busy board was offered only single
// picks: the walk spends the per-source cap on every 1-set before any
// 2-set. With a policy's ranking (Options.OrderTargets) the clause also
// offers its fullest set on each side of the table, inside the cap.

const oracleLordWindgrace = "38a55562-1e2d-4240-9454-219a4a25d38d"

// windgraceTable puts Lord Windgrace at 11 loyalty and two creatures on
// the active seat's side, and twelve creatures of rising power on the
// next seat's. It returns Windgrace, the opponent's creatures and the
// power of every creature, for a ranking.
func windgraceTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID, []uuid.UUID, map[uuid.UUID]float64) {
	t.Helper()
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(active)
	wg := battlefieldCard(g, active, game.Card{
		Name: "Lord Windgrace", TypeLine: "Legendary Planeswalker — Windgrace",
		OracleID: oracleLordWindgrace, Counters: map[string]int{"loyalty": 11},
	})
	power := map[uuid.UUID]float64{wg: 20}
	var mine, theirs []uuid.UUID
	for i := 0; i < 2; i++ {
		id := battlefieldCard(g, active, creature(fmt.Sprintf("Mine %d", i), "{G}", 10+i, 10+i))
		mine = append(mine, id)
		power[id] = float64(10 + i)
	}
	for i := 0; i < 12; i++ {
		id := battlefieldCard(g, opp, creature(fmt.Sprintf("Theirs %d", i), "{G}", i+1, i+1))
		theirs = append(theirs, id)
		power[id] = float64(i + 1)
	}
	advanceTo(t, g, game.StepPrecombatMain)
	return g, active, wg, mine, theirs, power
}

// minusElevens is the −11 activations among moves, each as its target ids.
func minusElevens(t *testing.T, moves []legal.Move, wg uuid.UUID) [][]string {
	t.Helper()
	var out [][]string
	for _, m := range activationsOf(moves, wg) {
		if !strings.Contains(m.Label, "−11") {
			continue
		}
		out = append(out, boundTargetIDs(t, m))
	}
	return out
}

func TestUpToSixTargetsOffersTheFullestSetUnderARanking(t *testing.T) {
	g, active, wg, mine, theirs, power := windgraceTable(t)
	moves := legal.EnumerateForWithOptions(g, active.ID, legal.Options{
		OrderTargets:      func(c legal.TargetCandidate) float64 { return power[c.ID] },
		FullestTargetSets: true,
	})
	sets := minusElevens(t, moves, wg)
	if len(sets) == 0 {
		t.Fatalf("no −11 was offered: %v", labels(moves))
	}
	want := map[string]bool{}
	for _, id := range theirs[6:] {
		want[id.String()] = true
	}
	found, ownFull := false, false
	for _, s := range sets {
		if len(s) == 6 {
			all := true
			for _, id := range s {
				if !want[id] {
					all = false
				}
			}
			found = found || all
		}
		if len(s) == 3 && contains(s, wg) && contains(s, mine[0]) && contains(s, mine[1]) {
			ownFull = true
		}
	}
	if !found {
		t.Errorf("the −11 naming the opponent's six best creatures was not offered; offered %d sets, sizes %v", len(sets), sizes(sets))
	}
	if !ownFull {
		t.Errorf("the fullest set on the seat's own side (Windgrace and its two creatures) was not offered; sizes %v", sizes(sets))
	}
	dispatchAll(t, g, active.ID, activationsOf(moves, wg))
}

// Without a ranking the list is what it was: the walk's single picks.
func TestUpToSixTargetsWithoutARankingIsUnchanged(t *testing.T) {
	g, active, wg, _, _, _ := windgraceTable(t)
	for _, s := range minusElevens(t, legal.EnumerateFor(g, active.ID), wg) {
		if len(s) > 1 {
			t.Errorf("an unranked enumeration offered a %d-target −11; the walk's cap should hold only single picks here", len(s))
		}
	}
}

func sizes(sets [][]string) []int {
	out := make([]int, len(sets))
	for i, s := range sets {
		out[i] = len(s)
	}
	return out
}
