package legal_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// opening_bottom_test.go is Options.EveryOpeningBottom (#8590): a bot's
// London mulligan bottom pick is offered every answer, not the walk's
// first 12 in hand order.

// bottomPicks takes mulligans for the first seat to decide until it owes `owe` cards, keeps,
// and returns the bottom pick's answers under opts, as sorted card sets.
func bottomPicks(t *testing.T, owe int, opts legal.Options) [][]string {
	t.Helper()
	for taken := 1; taken <= 6; taken++ {
		if sets := bottomPicksAfter(t, taken, opts); len(sets) > 0 && len(sets[0]) == owe {
			return sets
		}
	}
	t.Fatalf("no number of mulligans left the seat owing %d", owe)
	return nil
}

func bottomPicksAfter(t *testing.T, taken int, opts legal.Options) [][]string {
	t.Helper()
	g := newTableMulligans(t)
	seat := g.Seats[g.MulliganDecider()]
	// The seats decide in turn: the other one keeps, ours mulligans
	// `taken` times and then keeps.
	for range 20 {
		i := g.MulliganDecider()
		if i < 0 || seat.HandKept {
			break
		}
		var err error
		switch {
		case g.Seats[i] != seat:
			err = g.KeepHand(g.Seats[i].ID)
		case taken > 0:
			taken--
			err = g.Mulligan(seat.ID, 7)
		default:
			err = g.KeepHand(seat.ID)
		}
		if err != nil {
			t.Fatalf("seat %d: %v", i, err)
		}
	}
	var sets [][]string
	for _, m := range legal.EnumerateForWithOptions(g, seat.ID, opts) {
		if m.Kind != legal.KindChoice {
			continue
		}
		var p struct {
			CardIDs []string `json:"card_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatalf("unmarshal %q: %v", m.Label, err)
		}
		slices.Sort(p.CardIDs)
		sets = append(sets, p.CardIDs)
	}
	return sets
}

func distinctSets(sets [][]string) int {
	seen := map[string]bool{}
	for _, s := range sets {
		b, _ := json.Marshal(s)
		seen[string(b)] = true
	}
	return len(seen)
}

func TestEveryOpeningBottomOffersEveryPair(t *testing.T) {
	worth := func(legal.TargetCandidate) float64 { return 0 }
	for _, tc := range []struct{ owe, all int }{{2, 21}, {3, 35}} {
		on := bottomPicks(t, tc.owe, legal.Options{OrderTargets: worth, EveryOpeningBottom: true})
		if got := distinctSets(on); got != tc.all || len(on) != tc.all {
			t.Errorf("owe %d, on: %d answers (%d distinct), want all %d", tc.owe, len(on), got, tc.all)
		}
		off := bottomPicks(t, tc.owe, legal.Options{OrderTargets: worth})
		if len(off) != 12 {
			t.Errorf("owe %d, off: %d answers, want the walk's 12", tc.owe, len(off))
		}
		// A caller with no bot hook is offered what it was before.
		plain := bottomPicks(t, tc.owe, legal.Options{EveryOpeningBottom: true})
		if len(plain) != 12 {
			t.Errorf("owe %d, no OrderTargets: %d answers, want the walk's 12", tc.owe, len(plain))
		}
	}
}

// One card to the bottom has seven answers either way.
func TestEveryOpeningBottomLeavesASingleCardAlone(t *testing.T) {
	worth := func(legal.TargetCandidate) float64 { return 0 }
	if got := len(bottomPicks(t, 1, legal.Options{OrderTargets: worth, EveryOpeningBottom: true})); got != 7 {
		t.Errorf("owe 1: %d answers, want 7", got)
	}
}
