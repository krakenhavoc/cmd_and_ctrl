package heuristic

import (
	"context"
	"sort"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lookahead_keep_prices_internal_test.go is #9920: the lookahead
// (`heuristic-lookahead`) got eight judged strength-suite positions
// wrong that the default heuristic gets right. Two switches, on in
// LookaheadConfig, bring that to none:
//
//   - LookaheadKeepPrices: the lookahead only re-ranks the casts it
//     weighs, so the best cast's price, which the hold-ups and the turn
//     plan compare against, is today's;
//   - LookaheadChannelsOffset: the mana, cards and drain channels only
//     make up a body's lead in the combat channel, since today's price
//     already counts what a draw draws.

// keepPrices hands out the same prices in the forecast's order.
func TestLookaheadKeepPricesOnlySwaps(t *testing.T) {
	cands := []lookCand{{index: 1, value: 3}, {index: 2, value: 2}, {index: 3, value: 1}}
	got := keepPrices(cands, map[int]float64{3: 5, 2: -0.5})
	want := map[int]float64{3: 2, 1: -1, 2: -1}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i, d := range want {
		if got[i] != d {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	var before, after []float64
	for _, c := range cands {
		before = append(before, c.value)
		after = append(after, c.value+got[c.index])
	}
	sort.Float64s(before)
	sort.Float64s(after)
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("prices changed: %v to %v", before, after)
		}
	}
}

// A tie on price plus adjustment goes to the higher price, and an
// adjustment that changes no order changes no price.
func TestLookaheadKeepPricesTiesKeepToday(t *testing.T) {
	cands := []lookCand{{index: 1, value: 1}, {index: 2, value: 2}}
	if got := keepPrices(cands, map[int]float64{1: 1}); len(got) != 0 {
		t.Fatalf("a tie moved prices: %v", got)
	}
	if got := keepPrices(cands, map[int]float64{1: 0.5}); len(got) != 0 {
		t.Fatalf("an unchanged order moved prices: %v", got)
	}
}

// laDrawOverBody is a 2/2 priced over a two-card draw that the
// forecast, without #9920's switches, raises above the 2/2: the
// channels count the draw's cards again, and the 2/2 adds no swing past
// the 3/3 across the table.
func laDrawOverBody(t *testing.T) (in aiseat.Input, body, draw int) {
	t.Helper()
	d := laCard(uuid.NewString(), 0, "Deep Study", "Sorcery", "{3}{U}", 0, 0)
	d.Purpose = &protocol.PurposeView{Draws: 2}
	return laInput(t, 40, laBody(), d), 1, 2
}

// laTop is the best price among the casts after the adjustment adj.
func laTop(p *Policy, in aiseat.Input, adj map[int]float64, idx ...int) (before, after float64, best int) {
	st := p.newState(in)
	before, after = -1e9, -1e9
	for _, i := range idx {
		v, _ := p.valueOf(st, in.Moves[i])
		before = max(before, v)
		if v+adj[i] > after {
			after, best = v+adj[i], i
		}
	}
	return before, after, best
}

// Keeping prices, the draw the forecast prefers takes the 2/2's price
// rather than rising above it.
func TestLookaheadKeepPricesKeepsTheBestPrice(t *testing.T) {
	in, body, draw := laDrawOverBody(t)
	for _, keep := range []bool{false, true} {
		cfg := LookaheadConfig()
		cfg.LookaheadKeepPrices = keep
		cfg.LookaheadChannelsOffset = false
		p := NewWithConfig(cfg)
		adj := laPrices(p, in)
		before, after, best := laTop(p, in, adj, body, draw)
		if best != draw {
			t.Fatalf("keep %v: the forecast no longer prefers the draw (%v)", keep, adj)
		}
		if keep && after != before {
			t.Fatalf("kept prices, but the best price moved from %.2f to %.2f (%v)", before, after, adj)
		}
		if !keep && after <= before {
			t.Fatalf("the test does not reach a raise: %.2f, %.2f (%v)", before, after, adj)
		}
	}
}

// A draw's cards are not counted a second time against a 2/2 that adds
// no swing: the channels make up no lead, so the 2/2 stays first.
func TestLookaheadChannelsOnlyOffsetABodysLead(t *testing.T) {
	in, body, draw := laDrawOverBody(t)
	for _, offset := range []bool{false, true} {
		cfg := LookaheadConfig()
		cfg.LookaheadKeepPrices = false
		cfg.LookaheadChannelsOffset = offset
		p := NewWithConfig(cfg)
		adj := laPrices(p, in)
		_, _, best := laTop(p, in, adj, body, draw)
		if offset && best != body {
			t.Fatalf("offset only, the draw still went over the 2/2: %v", adj)
		}
		if !offset && best != draw {
			t.Fatalf("the test does not reach the double count: %v", adj)
		}
	}
}

// The eight judged positions #9920 lists: the lookahead now picks what
// the default does in each.
func TestLookaheadAgreesOnTheJudgedPositions9920(t *testing.T) {
	for _, id := range []string{
		"judged-078ef0df-2808-s0", // Treasure Cruise, not Loran
		"judged-0cb874c7-1535-s2", // Guttersnipe, not Divination
		"judged-0dcc07de-1350-s3", // Read the Bones, not a pass
		"judged-143c9467-610-s0",  // Thran Dynamo, not Ghostly Pilferer
		"judged-221bc386-580-s1",  // Farseek, not Bristly Bill
		"judged-83d0e845-2411-s3", // hold for the Idol, not Mirko
		"judged-be29d9cf-1537-s2", // Y'shtola, not a pass
		"judged-fcde5115-634-s3",  // hold up, not Fact or Fiction
	} {
		in := loadStrengthPosition(t, id)
		want, err := New().Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		got, err := NewWithConfig(LookaheadConfig()).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		if got.Index != want.Index {
			t.Errorf("%s: lookahead %s (%s), default %s", id, in.Moves[got.Index].Label, got.Reason, in.Moves[want.Index].Label)
		}
	}
}
