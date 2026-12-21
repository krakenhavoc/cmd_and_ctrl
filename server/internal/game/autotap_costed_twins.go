package game

import (
	"reflect"

	"github.com/google/uuid"
)

// autotap_costed_twins.go — perf6 (#7107): the costed search explores
// one land of a kind, not every one.
//
// On a board of 28 Forests and 12 Islands the coloured search
// (costedSolver.colored) tries each Forest in turn for a {G}. Two
// Forests are interchangeable: swapping them maps every state of one's
// subtree onto a state of the other's, so when one Forest's subtree
// fails, the next Forest's fails too, after exactly as many nodes. A
// search that ran out of budget (AutoTapBudget, 10,000 nodes) spent
// nearly all of it proving that again for each Forest.
//
// So at each node, a candidate of an untapped permanent whose twin's
// matching candidate was tried there and failed is not explored again:
// the twin's node count is taken from the budget instead, and when the
// budget holds less, the search stops out of budget where it did
// before. The search returns the same plan, or the same failure with the
// same budget left (TestCostedTwinsSearchAsBefore); only its cost
// changes.
//
// Two permanents are twins when their ordinary candidates, in the
// search's order, are pairwise equal in every field but CardID and Ref,
// and none of them spends life or energy or carries trigger slots. A
// land under Dryad of the Ilysian Grove has five candidates, one per
// basic land type, and is the twin of every other such land.
//
//   - Equal fields: matchingFreeSlots, slotColorFor, usable and the
//     pain budget read only those, and tapping a permanent takes all its
//     candidates out (costedSolver.taken) for both alike.
//   - No life or energy: the generic recruiter (costedSolver.generic)
//     takes sources in the generic order, which ranks a candidate by its
//     permanent's colours too and breaks ties by index, so two twins may
//     sit apart in it. With nothing to spend, where a twin sits changes
//     which twin is recruited, never whether the generic mana is found.

// costedTwins is the twin classes of one search's ordinary candidates,
// built once the search has run long enough to need them
// (costedTwinsAfter).
type costedTwins struct {
	ordinary []tapSource
	// start is the search's budget when it began.
	start int
	// key[i] is ordinary candidate i's memo key: its permanent's class
	// and its place among the permanent's candidates; -1 for none.
	key   []int
	keys  int
	built bool
	// failed[ri] is the memo of the coloured search's node at depth ri
	// (one node per depth is open at a time), reused across nodes.
	failed [][]int
}

// costedTwinsOn switches the twin skip; tests compare the search with
// it off.
var costedTwinsOn = true

// costedTwinsAfter is how many nodes a search spends before it looks
// for twins. Most searches find a plan in a few dozen nodes, and the
// classes cost more than they save there. The skip is exact whenever it
// starts: a twin explored before it is explored again, as before.
var costedTwinsAfter = 256

// twinKey is source i's memo key, or -1 when it has no twin (or the
// search has not looked for twins yet).
func (s *costedSolver) twinKey(i int) int {
	t := s.twins
	if t == nil || !costedTwinsOn || s.srcs[i].ord < 0 {
		return -1
	}
	if !t.built {
		if t.start-*s.budget < costedTwinsAfter {
			return -1
		}
		t.build()
	}
	return t.key[s.srcs[i].ord]
}

// blank is depth ri's memo, every key -1.
func (t *costedTwins) blank(ri int) []int {
	for len(t.failed) <= ri {
		t.failed = append(t.failed, nil)
	}
	out := t.failed[ri]
	if cap(out) < t.keys {
		out = make([]int, t.keys)
		t.failed[ri] = out
	}
	out = out[:t.keys]
	for i := range out {
		out[i] = -1
	}
	return out
}

func (t *costedTwins) build() {
	t.built = true
	t.key = make([]int, len(t.ordinary))
	for i := range t.key {
		t.key[i] = -1
	}
	// Each permanent's candidates, in order.
	var perms [][]int
	at := make(map[uuid.UUID]int, len(t.ordinary))
	for i, s := range t.ordinary {
		p, ok := at[s.CardID]
		if !ok {
			p = len(perms)
			at[s.CardID] = p
			perms = append(perms, nil)
		}
		perms[p] = append(perms[p], i)
	}
	// Each class's representative permanent and first key.
	type class struct{ rep, base int }
	var classes []class
	for p, cands := range perms {
		ok := true
		for _, i := range cands {
			if !twinable(t.ordinary[i]) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		c := -1
		for ci, cl := range classes {
			if t.sameCandidates(perms[cl.rep], cands) {
				c = ci
				break
			}
		}
		if c < 0 {
			c = len(classes)
			classes = append(classes, class{rep: p, base: t.keys})
			t.keys += len(cands)
		}
		for k, i := range cands {
			t.key[i] = classes[c].base + k
		}
	}
}

// sameCandidates reports whether two permanents' candidate lists are
// pairwise twins.
func (t *costedTwins) sameCandidates(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !sameTwin(t.ordinary[a[k]], t.ordinary[b[k]]) {
			return false
		}
	}
	return true
}

// twinable reports whether a candidate may have twins at all.
func twinable(s tapSource) bool {
	return s.Pain == 0 && s.Energy == 0 && s.TriggerSlots == 0 && len(s.TriggerFrom) == 0
}

// sameTwin reports whether two candidates are equal in every field but
// their identity. reflect.DeepEqual, so a field added to tapSource is
// compared without anyone remembering to.
func sameTwin(a, b tapSource) bool {
	a.CardID, b.CardID = uuid.Nil, uuid.Nil
	a.Ref, b.Ref = "", ""
	return reflect.DeepEqual(a, b)
}
