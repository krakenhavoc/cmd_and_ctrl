package game

// autotap_held_painless.go — tap48 (#8184): the held-cards judge (ADR
// 0136) asks whether each held card could still be paid for, and not
// what paying it would cost. Two plans that spend no life now could then
// leave a held card payable only with life. With an Island, Underground
// River, Fetid Heath and a Swamp, a {1} was paid with Fetid Heath's {C}:
// the held {B}{B} was "payable" from the Swamp and the River's {B}, for
// 1 life, where the Island pays the {1} and the Swamp funds Fetid Heath's
// {B}{B} for none.
//
// So the judge counts the payable held cards once more with the
// planner's life budget at 0 (autoTapWish.painless). ORDERING ONLY, like
// every held-card count: each comparison still asks
// heldThrift.noDearerThan, so no life, Treasure, card or extra tap is
// spent now to save life later. The count ranks after every count of
// what stays payable and after keep (heldScore.better), so a Keep source
// (#6690: Noble Hierarch beside City of Brass and a Mountain) is still
// left untapped though the held {R} then costs a point of life; whether
// it should be is the owner's question on #8184.

import "github.com/google/uuid"

// heldPainlessCount is how many of `alone` (the held cards payable from
// the sources not in `out`) are payable from them without life. With no
// source left that costs life, that is every one of them, and no solve
// is spent.
func (j *heldJudge) heldPainlessCount(alone []heldCard, out map[uuid.UUID]bool, sources []tapSource) int {
	if len(alone) == 0 || !painLeft(sources, out) {
		return len(alone)
	}
	j.painless = true
	defer func() { j.painless = false }()
	n := 0
	for _, h := range alone {
		if j.payable(h, out) {
			n++
		}
	}
	return n
}

// painLeft reports whether a source not in `out` costs life to tap.
func painLeft(sources []tapSource, out map[uuid.UUID]bool) bool {
	for i := range sources {
		if sources[i].Pain > 0 && !out[sources[i].CardID] {
			return true
		}
	}
	return false
}
