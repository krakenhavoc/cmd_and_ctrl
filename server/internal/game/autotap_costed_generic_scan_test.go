package game

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// freeSlotFor is the scan generic() made for every generic mana before
// perf6 (#7107): a free slot of a used source that may pay a generic
// mana owner `owner` owes, colourless first, or (-1, -1).
func (s *costedSolver) freeSlotFor(owner int) (int, int) {
	bi, bk := -1, -1
	for i := range s.srcs {
		if !s.used[i] || s.srcs[i].pos >= owner {
			continue
		}
		for k, slot := range s.srcs[i].Slots {
			if s.consumed[i][k] {
				continue
			}
			if len(slot.Options) == 1 && slot.Options[0] == "C" {
				return i, k
			}
			if bi < 0 {
				bi, bk = i, k
			}
		}
	}
	return bi, bk
}

// genericByScan is generic() as it was before perf6, one freeSlotFor
// scan per generic mana.
func (s *costedSolver) genericByScan() bool {
	type booking struct{ i, k int }
	var booked []booking
	var recruited []int
	undo := func() {
		for n := len(booked) - 1; n >= 0; n-- {
			s.unbook(booked[n].i, booked[n].k)
		}
		for n := len(recruited) - 1; n >= 0; n-- {
			s.unuse(recruited[n])
		}
	}
	order := s.genericOrderOnce()
	next := 0
	for owner := 0; owner <= s.m; owner++ {
		units := s.spellGeneric + s.deferred
		if owner < s.m {
			units = s.costGeneric[owner]
		}
		for units > 0 {
			i, k := s.freeSlotFor(owner)
			if i < 0 {
				r := -1
				for ; next < len(order); next++ {
					if c := order[next]; !s.used[c] && s.usable(c) {
						r = c
						next++
						break
					}
				}
				if r < 0 {
					undo()
					return false
				}
				s.use(r)
				recruited = append(recruited, r)
				continue
			}
			s.book(i, k, owner, genericColorFor(s.srcs[i].Slots[k]))
			booked = append(booked, booking{i, k})
			units--
		}
	}
	return true
}

// TestCostedGenericBooksAsScan checks perf6's generic(), which collects
// each owner's free slots once, against the per-mana scan it replaced:
// on random solver states, the same answer and the same bookings,
// recruits and pain left, success or failure. Each state is asked twice,
// so the second call also runs on the scratch the first left.
func TestCostedGenericBooksAsScan(t *testing.T) {
	rng := rand.New(rand.NewPCG(7107, 2))
	shapes := [][]ProducedManaEntry{
		{{Options: []string{"C"}}},
		{{Options: []string{"G"}}},
		{{Options: []string{"G", "U"}}},
		{{Options: []string{"C"}}, {Options: []string{"C"}}},
		{{Options: []string{"G"}}, {Options: []string{"C"}}},
		{{Options: []string{"W", "U", "B", "R", "G"}}},
	}
	build := func(seed uint64) *costedSolver {
		r := rand.New(rand.NewPCG(seed, 1))
		m := r.IntN(3)
		budget := 1 << 30
		s := &costedSolver{m: m, taken: map[uuid.UUID]bool{}, costGeneric: make([]int, m),
			spellGeneric: r.IntN(12), deferred: r.IntN(2), pain: spendBudget{life: r.IntN(3)}, budget: &budget}
		for range r.IntN(3) {
			s.add(costedSrc{tapSource: tapSource{CardID: uuid.New(), Slots: shapes[r.IntN(3)]}, pos: posFloating, ord: -1}, true)
		}
		var ids []uuid.UUID
		for range 3 + r.IntN(25) {
			id := uuid.New()
			if len(ids) > 0 && r.IntN(4) == 0 {
				id = ids[r.IntN(len(ids))]
			}
			ids = append(ids, id)
			src := tapSource{CardID: id, Slots: shapes[r.IntN(len(shapes))]}
			if r.IntN(5) == 0 {
				src.Pain = 1
			}
			used := !s.isTaken(id) && r.IntN(3) == 0
			s.add(costedSrc{tapSource: src, pos: posOrdinary, ord: -1}, false)
			if used {
				s.use(len(s.srcs) - 1)
			}
		}
		for j := range m {
			s.add(costedSrc{tapSource: tapSource{CardID: uuid.New(), Slots: shapes[3+r.IntN(2)]}, pos: j, ord: -1}, true)
			s.costGeneric[j] = r.IntN(3)
		}
		for i := range s.srcs {
			for k := range s.consumed[i] {
				if s.used[i] && r.IntN(3) == 0 {
					s.book(i, k, m, "G")
				}
			}
		}
		return s
	}
	type state struct {
		Used     []bool
		Consumed [][]bool
		Owner    [][]int
		Color    [][]string
		Taken    map[uuid.UUID]bool
		Pain     spendBudget
	}
	snap := func(s *costedSolver) state {
		st := state{Used: append([]bool(nil), s.used...), Taken: map[uuid.UUID]bool{}, Pain: s.pain}
		for i := range s.srcs {
			st.Consumed = append(st.Consumed, append([]bool(nil), s.consumed[i]...))
			st.Owner = append(st.Owner, append([]int(nil), s.owner[i]...))
			st.Color = append(st.Color, append([]string(nil), s.color[i]...))
		}
		for id := range s.cardIdx {
			if s.isTaken(id) {
				st.Taken[id] = true
			}
		}
		return st
	}
	seededReader := func(seed uint64) *rand.ChaCha8 {
		var b [32]byte
		for i := range 8 {
			b[i] = byte(seed >> (8 * i))
		}
		return rand.NewChaCha8(b)
	}
	var ok, failed int
	for trial := range 3000 {
		seed := rng.Uint64()
		uuid.SetRand(seededReader(seed))
		want := build(seed)
		uuid.SetRand(seededReader(seed))
		got := build(seed)
		uuid.SetRand(nil)
		if !reflect.DeepEqual(snap(want), snap(got)) {
			t.Fatalf("trial %d: the two builds differ", trial)
		}
		for call := range 2 {
			w := want.genericByScan()
			g := got.generic()
			if w != g || !reflect.DeepEqual(snap(want), snap(got)) {
				t.Fatalf("trial %d call %d: generic() = %v, the scan %v, or the bookings differ:\n got  %+v\n want %+v", trial, call, g, w, snap(got), snap(want))
			}
			if w {
				ok++
			} else {
				failed++
			}
		}
	}
	if ok < 500 || failed < 500 {
		t.Fatalf("trials too one-sided: %d paid, %d failed", ok, failed)
	}
}
