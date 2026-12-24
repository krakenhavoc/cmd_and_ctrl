package legal

import (
	"sort"

	"github.com/google/uuid"
)

// UntapOrder ranks one land of an "untap up to N lands" prompt (Frantic
// Search, Peregrine Drake): HIGHER is untapped first. The sort is stable,
// so equal prices keep the prompt's order. An ordering rather than a
// filter: every set within the prompt's bounds stays legal.
//
// It exists for DiscardOrder's reason (#7634): with twelve lands tapped
// the cap leaves four sets of three, all of them holding the first two
// lands, so the land a seat's next spell needs could be in none of them.
type UntapOrder func(c TargetCandidate) float64

// bestUntapFirst orders an untap prompt's lands by the seat's
// Options.OrderUntap, highest first, on a fresh slice. A no-op without the
// hook.
func (e *enumerator) bestUntapFirst(pool []uuid.UUID) []uuid.UUID {
	if e.opts.OrderUntap == nil || len(pool) < 2 {
		return pool
	}
	out := append([]uuid.UUID(nil), pool...)
	score := make(map[uuid.UUID]float64, len(out))
	for _, id := range out {
		score[id] = e.opts.OrderUntap(TargetCandidate{ID: id})
	}
	sort.SliceStable(out, func(i, j int) bool { return score[out[i]] > score[out[j]] })
	return out
}
