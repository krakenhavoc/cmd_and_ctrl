package legal

import (
	"sort"

	"github.com/google/uuid"
)

// SearchOrder ranks one candidate of a library search (Entomb, Vile
// Entomber, Survival of the Fittest, a tutor): HIGHER is offered first.
// The sort is stable, so equal prices keep the engine's library order. An
// ordering rather than a filter: every pick the search allows stays legal.
//
// It exists for DiscardOrder's reason (#8154): a search that can find any
// card offers MaxExpansionPerSource picks, so an Entomb over an 89-card
// library offered the first twelve cards in library order, and the card
// the seat wanted was in none of them. Lands are folded by name first
// (interchangeableSearchPool), so a basic-land search is not cut.
type SearchOrder func(c TargetCandidate) float64

// bestSearchFirst orders a search's candidate pool by the seat's
// Options.OrderSearch, highest first, on a fresh slice. A no-op without
// the hook.
func (e *enumerator) bestSearchFirst(pool []uuid.UUID) []uuid.UUID {
	if e.opts.OrderSearch == nil || len(pool) < 2 {
		return pool
	}
	out := append([]uuid.UUID(nil), pool...)
	score := make(map[uuid.UUID]float64, len(out))
	for _, id := range out {
		score[id] = e.opts.OrderSearch(TargetCandidate{ID: id})
	}
	sort.SliceStable(out, func(i, j int) bool { return score[out[i]] > score[out[j]] })
	return out
}
