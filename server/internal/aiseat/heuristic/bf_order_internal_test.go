package heuristic

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bf_order_internal_test.go (#10238): a price summed over the battlefield
// is the same number every time the same board is priced. At seed 2920113
// turn 10 wipeBoardShare summed st.bf in map order, so the last bit of
// Farewell's mode sets moved between runs and one binary cast it with or
// without "Exile all graveyards".

// bfOrderState is a two-seat board of twelve opposing creatures of
// assorted sizes, whose values do not add exactly in floating point, with
// fresh instance IDs each call.
func bfOrderState(t *testing.T) (*state, []string) {
	t.Helper()
	me, opp := uuid.New(), uuid.New()
	v := protocol.GameView{ID: "g", Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
	v.Seats = []protocol.PlayerView{{ID: me.String(), Seat: 0, Life: 40}, {ID: opp.String(), Seat: 1, Life: 37}}
	var order []string
	for i := 0; i < 12; i++ {
		id := uuid.NewString()
		order = append(order, id)
		v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
			InstanceID: id, Name: fmt.Sprintf("Beast %d", i), Owner: opp.String(), Controller: opp.String(),
			TypeLine: "Creature — Beast", Power: 1 + i*7%5, Toughness: 1 + i*3%7, ManaCost: []string{"{1}", "{2}{G}", "{3}{G}{G}", "{G}"}[i%4],
		})
	}
	v.Battlefield.Count = len(v.Battlefield.Cards)
	return NewWithConfig(DefaultConfig()).newState(aiseat.Input{View: v, Seat: me}), order
}

func TestBFCardsFollowsTheViewsOrder(t *testing.T) {
	st, order := bfOrderState(t)
	check := func(what string, s *state, want []string) {
		t.Helper()
		got := s.bfCards()
		if len(got) != len(want) {
			t.Fatalf("%s: %d cards, want %d", what, len(got), len(want))
		}
		for i, c := range got {
			if c.InstanceID != want[i] {
				t.Fatalf("%s: card %d is %s, want %s (the view's order)", what, i, c.InstanceID, want[i])
			}
		}
	}
	for range 20 {
		check("the state", st, order)
	}
	// A state that rebuilds bf gets its own order, not the cache of the
	// state it was copied from.
	check("without the fourth creature", st.withoutPermanent(order[3]), append(append([]string(nil), order[:3]...), order[4:]...))
	check("the state again", st, order)
}

func TestWipeBoardShareIsTheSameEveryTime(t *testing.T) {
	cfg := DefaultConfig()
	if !cfg.WipeReserveThinsOnBoards {
		t.Skip("WipeReserveThinsOnBoards is off")
	}
	sweeps := []protocol.SweepView{{Matches: "creatures", How: "exile"}}
	var want uint64
	for i := range 200 {
		st, _ := bfOrderState(t)
		got := st.wipeBoardShare(cfg, sweeps, 0, nil)
		if got >= 1 {
			t.Fatalf("share %v: the board is too small to test the sum", got)
		}
		if i == 0 {
			want = math.Float64bits(got)
		} else if b := math.Float64bits(got); b != want {
			t.Fatalf("pricing %d gave %x, the first %x: the sum follows map order", i, b, want)
		}
	}
}

// No loop in the policy ranges the battlefield map itself: bfCards is the
// order a replay sees again (#10238). A lookup by ID (st.bf[id]) is fine.
func TestNoLoopRangesTheBattlefieldMap(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	ranged := regexp.MustCompile(`range [A-Za-z_][A-Za-z_0-9.]*\.bf\s*\{`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "bf_order.go" {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if ranged.MatchString(line) {
				t.Errorf("%s:%d ranges st.bf, whose order changes every run; range st.bfCards() instead (bf_order.go)", f, i+1)
			}
		}
	}
}
