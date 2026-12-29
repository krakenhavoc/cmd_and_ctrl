package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// gang_classes.go: the singles and pairs gangJoinUnder tries, worked out
// per class of interchangeable blockers instead of per blocker (#10073).
//
// gangJoinUnder tried the first candidate of each class (sameBlocker)
// alone, then walked every pair i < j and tried the first pair of each
// two classes. The walk itself was quadratic in the candidates, and so
// was finding each one's class: on seed 15903033's 578-permanent board,
// with hundreds of identical tokens, that was most of a 128 s pass, for a
// handful of distinct tries. blockerClassTries lists the same tries in
// the same order from the classes alone.

// blockerClassTries is the tries in the order gangJoinUnder made them:
// each class's first candidate alone, by index, then each pair of
// classes (a class with itself when it has two members), as the first
// pair i < j a walk over every pair reaches, in that walk's order.
func blockerClassTries(cands []*protocol.CardView) [][]int {
	// reps is each class's first candidate, second its second (or -1).
	var reps, second []int
	for i := range cands {
		found := false
		for k, r := range reps {
			if sameBlocker(cands[i], cands[r]) {
				if second[k] < 0 {
					second[k] = i
				}
				found = true
				break
			}
		}
		if !found {
			reps, second = append(reps, i), append(second, -1)
		}
	}
	tries := make([][]int, 0, len(reps)+len(reps)*(len(reps)+1)/2)
	for _, r := range reps {
		tries = append(tries, []int{r})
	}
	// The walk reaches classes r < s first at (r, s), both their first
	// members, and a class with itself at (r, its second member).
	var pairs [][]int
	for k, r := range reps {
		if second[k] >= 0 {
			pairs = append(pairs, []int{r, second[k]})
		}
		for _, s := range reps[k+1:] {
			pairs = append(pairs, []int{r, s})
		}
	}
	slices.SortFunc(pairs, func(a, b []int) int {
		if a[0] != b[0] {
			return a[0] - b[0]
		}
		return a[1] - b[1]
	})
	return append(tries, pairs...)
}
