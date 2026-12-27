package game

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// autotap_held_solve_memo_test.go: the held-card judge's kept solves
// (#8623) are the solves' answers, and a key tells two questions apart.

// Every held card's answer, with and without life to spend, for every
// single source and every pair of sources left out and tapped, is the
// solve's; the count against the judge's cap is the same; and a question
// asked again is not solved again.
func TestKeptHeldSolvesAnswerAsTheSolves(t *testing.T) {
	g, p, ids := heldMemoBoard(t)
	g.WithWriteLock(func() {
		held := heldCardsFor(g, p.ID, uuid.Nil)
		lands := landDropColors(g, p.ID)
		outs := []map[uuid.UUID]bool{{}}
		for i, a := range ids {
			outs = append(outs, map[uuid.UUID]bool{a: true}, map[uuid.UUID]bool{a: false})
			for _, b := range ids[i+1:] {
				outs = append(outs, map[uuid.UUID]bool{a: true, b: true})
			}
		}
		memo, solving := NewManaSourceMemo(g), NewManaSourceMemo(g)
		solving.noHeldSolves = true
		seen := map[bool]int{}
		pass := func() {
			for _, painless := range []bool{false, true} {
				for i, out := range outs {
					kept := &heldJudge{g: g, controller: p.ID, held: held, lands: lands, sources: memo, painless: painless}
					fresh := &heldJudge{g: g, controller: p.ID, held: held, lands: lands, sources: solving, painless: painless}
					if i%2 == 1 {
						kept.tapped, fresh.tapped = map[uuid.UUID]bool{ids[0]: true}, map[uuid.UUID]bool{ids[0]: true}
					}
					for k, h := range held {
						want, got := fresh.payable(h, out), kept.payable(h, out)
						if got != want {
							t.Errorf("held card %d, out %v, painless %v: kept %v, solved %v", k, out, painless, got, want)
						}
						seen[want]++
					}
					if a, b := kept.dearLeft(out), fresh.dearLeft(out); a != b {
						t.Errorf("dearLeft out %v: kept %v, asked %v", out, a, b)
					}
					if kept.solves != fresh.solves {
						t.Errorf("out %v: %d solves counted with answers kept, %d without", out, kept.solves, fresh.solves)
					}
				}
			}
		}
		pass()
		if seen[true] == 0 || seen[false] == 0 {
			t.Fatalf("fixture: the comparison never saw both answers: %v", seen)
		}
		first := memo.solves[p.ID].Solved
		pass()
		if again := memo.solves[p.ID].Solved; again != first {
			t.Errorf("asking everything again made %d solves, want none", again-first)
		}
		if solving.solves != nil {
			t.Errorf("noHeldSolves kept answers")
		}
	})
}

// A key reads every field of a cost: one that changes any field either
// has another key or is not kept.
func TestHeldSolveKeyReadsEveryCostField(t *testing.T) {
	h := &heldSolveMemo{index: map[uuid.UUID]int{}}
	keyOf := func(c ParsedCost) (string, bool) {
		ok := h.key(heldSolvePlain, false, c, nil, nil)
		return string(h.buf), ok
	}
	base := ParsedCost{Generic: 1, Required: []ColorRequirement{{Options: []string{"W"}}}}
	plain, ok := keyOf(base)
	if !ok {
		t.Fatal("a plain cost is not kept")
	}
	costs := reflect.TypeFor[ParsedCost]()
	for i := range costs.NumField() {
		f := costs.Field(i)
		switch f.Name {
		case "folded":
			c := base
			c.folded.n = 1
			if _, ok := keyOf(c); ok {
				t.Error("a folded cost is kept")
			}
			continue
		case "Required": // the loop below
			continue
		}
		c := base
		moveField(t, f.Name, reflect.ValueOf(&c).Elem().Field(i))
		if k, ok := keyOf(c); ok && k == plain {
			t.Errorf("ParsedCost.%s is not in the key", f.Name)
		}
	}
	reqs := reflect.TypeFor[ColorRequirement]()
	for i := range reqs.NumField() {
		c := base
		c.Required = []ColorRequirement{base.Required[0]}
		moveField(t, reqs.Field(i).Name, reflect.ValueOf(&c.Required[0]).Elem().Field(i))
		if k, ok := keyOf(c); ok && k == plain {
			t.Errorf("ColorRequirement.%s is not in the key", reqs.Field(i).Name)
		}
	}
}

// moveField gives v another value.
func moveField(t *testing.T, name string, v reflect.Value) {
	t.Helper()
	switch v.Kind() {
	case reflect.Int:
		v.SetInt(v.Int() + 1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(v.Uint() + 1)
	case reflect.Bool:
		v.SetBool(!v.Bool())
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 2, 2))
	default:
		t.Fatalf("field %s is a %s: teach moveField, and check heldSolveMemo.key reads it", name, v.Kind())
	}
}

// Which card is out, out only as a sacrifice, or tapped are three
// questions.
func TestHeldSolveKeyTellsTheSetsApart(t *testing.T) {
	h := &heldSolveMemo{index: map[uuid.UUID]int{}}
	a, b := uuid.New(), uuid.New()
	on := func(id uuid.UUID, v bool) map[uuid.UUID]bool { return map[uuid.UUID]bool{id: v} }
	seen := map[string]int{}
	for i, q := range []struct {
		kind        heldSolveKind
		painless    bool
		out, tapped map[uuid.UUID]bool
	}{
		{},
		{kind: heldSolveCheapCosted},
		{painless: true},
		{out: on(a, true)},
		{out: on(a, false)},
		{tapped: on(a, true)},
		{out: on(b, true)},
		{out: map[uuid.UUID]bool{a: true, b: true}},
		{out: on(a, true), tapped: on(b, true)},
	} {
		if !h.key(q.kind, q.painless, ParsedCost{Generic: 1}, q.out, q.tapped) {
			t.Fatalf("question %d is not kept", i)
		}
		if j, dup := seen[string(h.buf)]; dup {
			t.Errorf("questions %d and %d share a key", j, i)
		}
		seen[string(h.buf)] = i
	}
}

// A kept answer carries that its gather met a tap-then-sacrifice pair, so
// a held card only the pair pays is still found the second time.
func TestAKeptHeldSolveStillAsksForThePair(t *testing.T) {
	g, me := restrictedBoard(t)
	pushRamos(g, me, "Skull of Ramos", "{B}")
	memo := NewManaSourceMemo(g)
	for ask := range 3 {
		j := &heldJudge{g: g, controller: me.ID, sources: memo}
		if !j.payable(heldCard{cost: costFor(t, "{B}{B}")}, nil) {
			t.Errorf("ask %d: {B}{B} is not payable from the Skull's two rows", ask+1)
		}
	}
	if h := memo.solves[me.ID]; h.Solved >= h.Asked {
		t.Errorf("%d solves for %d questions: nothing was kept", h.Solved, h.Asked)
	}
}
