package game

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestCostedTwinsSearchAsBefore checks perf6's twin skip
// (autotap_costed_twins.go) against the search without it, on random
// boards: the same plan, or the same failure with the same budget left
// and the same out-of-budget answer. The boards mix twins with what
// must not be twinned: painlands and a land of two candidates (one
// pays life), snow and legendary lands, a two-mana rock, Signets and a
// filter that owe mana, floating mana, and budgets small enough to run
// out part-way.
func TestCostedTwinsSearchAsBefore(t *testing.T) {
	rng := rand.New(rand.NewPCG(7107, 6))
	mustCost := func(s string) ParsedCost {
		c, err := ParseCost(s)
		if err != nil {
			t.Fatalf("ParseCost(%q): %v", s, err)
		}
		return c
	}
	slot := func(opts ...string) ProducedManaEntry { return ProducedManaEntry{Options: opts} }
	type shape func(id uuid.UUID, n int) []tapSource
	plain := func(base tapSource) shape {
		return func(id uuid.UUID, n int) []tapSource {
			s := base
			s.CardID = id
			s.Ref = fmt.Sprintf("ref-%d", n)
			s.Slots = append([]ProducedManaEntry(nil), base.Slots...)
			return []tapSource{s}
		}
	}
	ordinaryShapes := []shape{
		plain(tapSource{Slots: []ProducedManaEntry{slot("G")}}),
		plain(tapSource{Slots: []ProducedManaEntry{slot("U")}}),
		plain(tapSource{Slots: []ProducedManaEntry{slot("C")}}),
		plain(tapSource{Slots: []ProducedManaEntry{slot("G", "U")}}),
		plain(tapSource{Slots: []ProducedManaEntry{slot("G")}, Snow: true}),
		plain(tapSource{Slots: []ProducedManaEntry{slot("U")}, Legendary: true}),
		plain(tapSource{Slots: []ProducedManaEntry{slot("C"), slot("C")}}),
		plain(tapSource{Slots: []ProducedManaEntry{slot("G")}, Pain: 1}),
		// One land, two candidates: {C} free, {G} for 1 life.
		func(id uuid.UUID, n int) []tapSource {
			return []tapSource{
				{CardID: id, Slots: []ProducedManaEntry{slot("C")}},
				{CardID: id, Slots: []ProducedManaEntry{slot("G")}, Pain: 1},
			}
		},
		// One land, two free candidates.
		func(id uuid.UUID, n int) []tapSource {
			return []tapSource{
				{CardID: id, Slots: []ProducedManaEntry{slot("G")}},
				{CardID: id, Slots: []ProducedManaEntry{slot("U")}},
			}
		},
		// A Forest under Dryad of the Ilysian Grove: one candidate per
		// basic land type.
		func(id uuid.UUID, n int) []tapSource {
			var out []tapSource
			for _, c := range []string{"G", "W", "U", "B", "R"} {
				out = append(out, tapSource{CardID: id, Slots: []ProducedManaEntry{slot(c)}, Ref: "land:" + c})
			}
			return out
		},
		// An Island under the Dryad.
		func(id uuid.UUID, n int) []tapSource {
			var out []tapSource
			for _, c := range []string{"U", "W", "B", "R", "G"} {
				out = append(out, tapSource{CardID: id, Slots: []ProducedManaEntry{slot(c)}, Ref: "land:" + c})
			}
			return out
		},
		// A land whose candidates make different amounts: {C}{C}, or {G}.
		func(id uuid.UUID, n int) []tapSource {
			return []tapSource{
				{CardID: id, Slots: []ProducedManaEntry{slot("C"), slot("C")}},
				{CardID: id, Slots: []ProducedManaEntry{slot("G")}, Ref: "land:G"},
			}
		},
		// A Dryad land whose last candidate pays life: never a twin.
		func(id uuid.UUID, n int) []tapSource {
			return []tapSource{
				{CardID: id, Slots: []ProducedManaEntry{slot("G")}, Ref: "land:G"},
				{CardID: id, Slots: []ProducedManaEntry{slot("U")}, Pain: 1},
			}
		},
	}
	costedShapes := []tapSource{
		{Slots: []ProducedManaEntry{slot("G"), slot("U")}, Cost: mustCost("{1}")},
		{Slots: []ProducedManaEntry{slot("U"), slot("U")}, Cost: mustCost("{G}")},
		{Slots: []ProducedManaEntry{slot("G"), slot("G"), slot("G")}, Cost: mustCost("{2}")},
	}
	colours := []string{"G", "U", "C", "W"}

	var skipped, exhausted, found int
	for trial := range 400 {
		var ordinary, costed, floating []tapSource
		for si, sh := range ordinaryShapes {
			n := rng.IntN(7)
			if si >= 7 {
				n = rng.IntN(4)
			}
			for k := range n {
				ordinary = append(ordinary, sh(uuid.New(), k)...)
			}
		}
		rng.Shuffle(len(ordinary), func(a, b int) { ordinary[a], ordinary[b] = ordinary[b], ordinary[a] })
		for _, c := range costedShapes {
			for range rng.IntN(3) {
				s := c
				s.CardID = uuid.New()
				costed = append(costed, s)
			}
		}
		for range rng.IntN(3) {
			floating = append(floating, tapSource{CardID: uuid.New(), Slots: []ProducedManaEntry{slot(colours[rng.IntN(2)])}})
		}
		var b strings.Builder
		// The generic is set near what the board makes, where searches
		// run long: a little under, at, or a little over.
		most := map[uuid.UUID]int{}
		for _, o := range ordinary {
			most[o.CardID] = max(most[o.CardID], len(o.Slots))
		}
		made := len(floating)
		for _, n := range most {
			made += n
		}
		for _, c := range costed {
			made += len(c.Slots) - c.Cost.Generic - len(c.Cost.Required)
		}
		var coloured []string
		for range rng.IntN(7) {
			c := colours[rng.IntN(len(colours))]
			if c == "W" && rng.IntN(4) > 0 {
				c = "G"
			}
			coloured = append(coloured, c)
		}
		fmt.Fprintf(&b, "{%d}", max(0, made-len(coloured)-3+rng.IntN(5)))
		for _, c := range coloured {
			fmt.Fprintf(&b, "{%s}", c)
		}
		cost := mustCost(b.String()).unfolded()
		pain := spendBudget{life: rng.IntN(3)}
		budget := 20 + rng.IntN(2500)
		sortTapSources(costed)
		sortTapSources(ordinary)

		// Every other trial looks for twins from the first node, the
		// rest after costedTwinsAfter nodes, as a payment does.
		after := costedTwinsAfter
		if trial%2 == 0 {
			after = 0
		}
		costedTwinsOn = false
		wantPlan, wantOK, wantEx, wantLeft := searchCostedChains(costed, ordinary, floating, cost, 0, pain, budget, [5]int{})
		costedTwinsOn = true
		was := costedTwinsAfter
		costedTwinsAfter = after
		gotPlan, gotOK, gotEx, gotLeft := searchCostedChains(costed, ordinary, floating, cost, 0, pain, budget, [5]int{})
		costedTwinsAfter = was
		if gotOK != wantOK || gotEx != wantEx || gotLeft != wantLeft || !reflect.DeepEqual(gotPlan, wantPlan) {
			t.Fatalf("trial %d (cost %s, %d ordinary, %d costed, %d floating, life %d, budget %d): twins give ok=%v exhausted=%v left=%d, without ok=%v exhausted=%v left=%d\n got  %+v\n want %+v",
				trial, b.String(), len(ordinary), len(costed), len(floating), pain.life, budget, gotOK, gotEx, gotLeft, wantOK, wantEx, wantLeft, gotPlan, wantPlan)
		}
		switch {
		case wantOK:
			found++
		case wantEx:
			exhausted++
		}
		if !wantOK {
			skipped++
		}
	}
	costedTwinsOn = true
	// The trials must reach all three outcomes, or they test little.
	if found < 50 || exhausted < 50 || skipped-exhausted < 50 {
		t.Fatalf("trials too one-sided: %d found, %d out of budget, %d failed within budget", found, exhausted, skipped-exhausted)
	}
	t.Logf("%d found, %d out of budget, %d failed within budget", found, exhausted, skipped-exhausted)
}

// TestCostedTwinsKeys checks which candidates are twins: their
// permanents' candidate lists are equal but for identity, and none
// spends life.
func TestCostedTwinsKeys(t *testing.T) {
	g1 := []ProducedManaEntry{{Options: []string{"G"}}}
	c1 := []ProducedManaEntry{{Options: []string{"C"}}}
	a, b, c, d, e, f := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	ordinary := []tapSource{
		{CardID: a, Slots: g1, Ref: "x"},
		{CardID: b, Slots: []ProducedManaEntry{{Options: []string{"G"}}}, Ref: "y"},
		{CardID: c, Slots: g1, Snow: true},
		{CardID: d, Slots: g1, Pain: 1},
		{CardID: e, Slots: g1},
		{CardID: f, Slots: g1},
		{CardID: e, Slots: c1},
		{CardID: f, Slots: c1},
		{CardID: a, Slots: c1, Pain: 1},
	}
	budget := 0
	s := &costedSolver{twins: &costedTwins{ordinary: ordinary, start: costedTwinsAfter}, budget: &budget}
	for i, o := range ordinary {
		s.srcs = append(s.srcs, costedSrc{tapSource: o, pos: posOrdinary, ord: i})
	}
	var got []int
	for i := range ordinary {
		got = append(got, s.twinKey(i))
	}
	// a pays life with its second candidate; b and c are alone in
	// their class; e and f are twins of two candidates each.
	want := []int{-1, 0, 1, -1, 2, 2, 3, 3, -1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("keys %v, want %v", got, want)
	}
}

// BenchmarkPerf6CostedSearchFound is a costed search that finds its plan
// at once, on BenchmarkPerf5CostedSearchExhausted's board: the kind most
// payments make, which the twin skip must not slow (costedTwinsAfter).
func BenchmarkPerf6CostedSearchFound(b *testing.B) {
	g, p, _ := perf5SignetBoard(b)
	cost, err := ParseCost("{9}{G}{G}{U}")
	if err != nil {
		b.Fatal(err)
	}
	cost = cost.unfolded()
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, ok := g.autoTapCostedLocked(p, cost, 0, nil, &autoTapWish{}); !ok {
		b.Fatal("no plan for {9}{G}{G}{U} from 43 mana")
	}
	b.ReportAllocs()
	for b.Loop() {
		g.autoTapCostedLocked(p, cost, 0, nil, &autoTapWish{})
	}
}
