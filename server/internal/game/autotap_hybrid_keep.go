package game

import "strings"

// autotap_hybrid_keep.go — tap84, #9303. A hybrid pip ({U/B}, {G/W/P};
// CR 107.4e, 107.4f) is paid with one mana of either colour. The pool's
// coloured pass takes the first run in its order that pays it, so {U}{B}
// floating paid a {U/B} with the {U} beside a held {U} card and three
// lands that make no blue, where the {B} pays it and the {U} stays.
//
// For an auto-paid cast whose held cards need a colour (spendWish.keep,
// tap78), the pool also allocates the cost walking the runs of the needed
// colours after the rest of their restriction tier (keepLastOrder). It
// takes that allocation only when it pays the whole cost and leaves
// strictly more of the needed colours (keepCoverage), as tap80's
// twobridKept does. floatAfter, the held-cards judge's read of what a plan
// floats, pays a hybrid pip the same way.
//
// ORDERING ONLY: the alternative is taken only when it pays the whole
// cost, so whether a cost can be paid never changes, and which colour pays
// a hybrid pip is the player's choice under CR 601.2h. Manual payment and
// a cast with nothing held keep the old order (keep is zero for them).

// hasHybridPip reports whether `cost` has a coloured requirement that more
// than one colour pays.
func hasHybridPip(cost ParsedCost) bool {
	for _, r := range cost.Required {
		if !r.AnyMana && len(r.Options) > 1 {
			return true
		}
	}
	return false
}

// keepLastOrder is `order` with each run of a colour in `keep` moved after
// the other runs of its restriction tier (spendOrder sorts by restriction
// count first), the order otherwise kept. Nil when no run moves.
func keepLastOrder(p ManaPool, order []int, keep [5]int) []int {
	return tierLastOrder(p, order, func(i int) bool {
		k := strings.Index("WUBRG", p[i].Color)
		return len(p[i].Color) == 1 && k >= 0 && keep[k] > 0
	})
}

// tierLastOrder is `order` with each run `kept` names moved after the
// other runs of its restriction tier, the order otherwise kept. Nil when
// no run moves. keepLastOrder's walk, shared with #9930's
// (hybridLasting).
func tierLastOrder(p ManaPool, order []int, kept func(int) bool) []int {
	out := make([]int, 0, len(order))
	moved := false
	for start := 0; start < len(order); {
		end := start
		for end < len(order) && len(p[order[end]].Restrictions) == len(p[order[start]].Restrictions) {
			end++
		}
		var later []int
		for _, i := range order[start:end] {
			if kept(i) {
				later = append(later, i)
				continue
			}
			if len(later) > 0 {
				moved = true
			}
			out = append(out, i)
		}
		out = append(out, later...)
		start = end
	}
	if !moved {
		return nil
	}
	return out
}

// hybridKept is allocateRest's choice for a hybrid pip (see the file
// comment): the allocation that walks the needed colours last, for the
// cost as printed and for twobridKeptAsGeneric's, when it pays the whole
// cost and leaves more of the needed colours than `used`; else `used` and
// `xUsed` as they came.
func (p ManaPool) hybridKept(cost ParsedCost, xValue int, ctx ManaSpendContext, strategy ManaSpendStrategy, used, xUsed []int) ([]int, []int) {
	keep := ctx.keepColors()
	if keep == ([5]int{}) || !hasHybridPip(cost) {
		return used, xUsed
	}
	costs := []ParsedCost{cost}
	if alt, ok := twobridKeptAsGeneric(cost, keep); ok {
		costs = append(costs, alt)
	}
	best := p.keepCoverage(used, keep)
	for _, c := range costs {
		order := keepLastOrder(p, spendOrder(p, ctx.narrowedBy(c)), keep)
		if order == nil {
			continue
		}
		u, x, unpaid, need := p.allocateInOrder(c, xValue, ctx, strategy, order)
		if len(unpaid) > 0 || need > 0 {
			continue
		}
		if cov := p.keepCoverage(u, keep); cov > best {
			used, xUsed, best = u, x, cov
		}
	}
	return used, xUsed
}
