package legal

import (
	"sort"

	"github.com/google/uuid"
)

// phase_out_order.go is the enumerator's order for a phase-out pick (#8313,
// game.ChoosePhaseOut): Ripples of Potential's and Change of Plans' "choose
// any number ... to phase out". The subset walk offers a prefix of the pool
// at each size, so the permanents an opponent threatens go first: one an
// opposing creature is attacking, or one an opposing stack item targets.
// Each keeps its place among its own kind.

// threatenedFirst is pool with the threatened permanents first, on a fresh
// slice.
func (e *enumerator) threatenedFirst(pool []uuid.UUID) []uuid.UUID {
	if len(pool) < 2 {
		return pool
	}
	hit := map[uuid.UUID]bool{}
	for i := range e.g.Battlefield.Cards {
		c := &e.g.Battlefield.Cards[i]
		if c.AttackingTarget != uuid.Nil && c.Controller != e.seat {
			hit[c.AttackingTarget] = true
		}
	}
	for _, it := range e.g.StackMeta {
		if it == nil || it.Controller == e.seat {
			continue
		}
		for _, t := range it.Targets {
			hit[t.ID] = true
		}
	}
	out := append([]uuid.UUID(nil), pool...)
	sort.SliceStable(out, func(i, j int) bool { return hit[out[i]] && !hit[out[j]] })
	return out
}
