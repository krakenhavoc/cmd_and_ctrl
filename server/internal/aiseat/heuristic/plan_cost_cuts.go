package heuristic

import (
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_cost_cuts.go is Config.PlanCostCuts (#7614).
//
// The turn plan (plan.go) paid every member at the price its move charges
// now. A permanent that makes the next spell cheaper changes that price
// once it resolves, so a pair that fits only with the reducer first read
// as too dear, and the bot cast the biggest spell alone.
// judged-84c081bf-405-s1: six mana, Goreclaw, Terror of Qal Sisma ({3}{G})
// in the command zone and Polukranos, World Eater ({2}{G}{G}, 5/5) in
// hand. Goreclaw first makes Polukranos {G}{G} and both fit; the bot cast
// Rampaging Baloths for all six.
//
// With the switch, a set the bot can't pay for at today's prices is tried
// once more with its reducers first, the cheapest first, and the members
// after them at the price they leave. Two declared facts say what a
// reducer takes off, always from generic mana (CR 118.7a):
//
//   - `ability_rows[i].discounts` on the reducer: Goreclaw, Goblin
//     Electromancer, Foundry Inspector, and a colorless spell's Ugin, the
//     Ineffable (#8288);
//   - `purpose.affinity_for` on the spell (CR 702.41a): each permanent of
//     that type the plan puts out first takes {1} off. Only the permanent
//     itself is counted, not a token it makes.
//
// A set that can be paid at today's prices keeps §4's order, so a reducer
// goes first only when that is what lets the turn cast the whole set. A
// reducer whose discount reaches nothing the turn can also cast is priced
// as any other card.

// markCostCuts records, on each candidate, the generic mana it takes off
// each other candidate once it is on the battlefield.
func (p *Policy) markCostCuts(cands []*planCandidate) {
	if !p.cfg.PlanCostCuts {
		return
	}
	for _, a := range cands {
		a.cuts = nil
		if isLand(a.card) || !isPermanentSpell(a.card) || a.instant {
			continue
		}
		for _, b := range cands {
			if a == b {
				continue
			}
			if n := costCut(a.card, b.card); n > 0 {
				if a.cuts == nil {
					a.cuts = map[string]int{}
				}
				a.cuts[b.card.InstanceID] = n
			}
		}
	}
}

// costCut is the generic mana permanent a, once on the battlefield, takes
// off the cost of spell b.
func costCut(a, b *protocol.CardView) int {
	n := 0
	for i := range a.AbilityRows {
		if d := a.AbilityRows[i].Discounts; d != nil && discountReaches(d, b) {
			n += d.Amount
		}
	}
	if b.Purpose != nil && b.Purpose.AffinityFor != "" && hasTypeWord(a, b.Purpose.AffinityFor) {
		n++
	}
	return n
}

// discountReaches reports whether spell c has every part d sets.
func discountReaches(d *protocol.SpellDiscountView, c *protocol.CardView) bool {
	if d.TypeWords != "" && !hasTypeWord(c, d.TypeWords) {
		return false
	}
	if d.MinPower > 0 && c.Power < d.MinPower {
		return false
	}
	if d.Colorless && len(c.Colors) > 0 {
		return false
	}
	if d.Color == "" {
		return true
	}
	for _, col := range c.Colors {
		if col == d.Color {
			return true
		}
	}
	return false
}

// hasTypeWord reports whether c's type line has any of the
// space-separated words.
func hasTypeWord(c *protocol.CardView, words string) bool {
	for _, w := range strings.Fields(words) {
		for _, t := range strings.Fields(c.TypeLine) {
			if strings.EqualFold(w, t) {
				return true
			}
		}
	}
	return false
}

// cutsWithin is the most the members of mask take off each other.
func cutsWithin(cands []*planCandidate, mask uint) int {
	n := 0
	for i, a := range cands {
		if mask&(1<<i) == 0 || len(a.cuts) == 0 {
			continue
		}
		for j, b := range cands {
			if mask&(1<<j) != 0 {
				n += min(a.cuts[b.card.InstanceID], b.cost.generic)
			}
		}
	}
	return n
}

// reducersFirst is the order that pays for mask with its reducers first,
// each later member at the price the ones before it leave. False when no
// member reduces another, or when that order can't pay either. order is
// §4's.
func (s setSearch) reducersFirst(cands []*planCandidate, order []int, mask uint, scratch []manaUnit) ([]int, bool) {
	var first, rest []int
	for _, i := range order {
		if mask&(1<<i) == 0 {
			continue
		}
		reduces := false
		for j, b := range cands {
			if mask&(1<<j) != 0 && cands[i].cuts[b.card.InstanceID] > 0 {
				reduces = true
				break
			}
		}
		if reduces {
			first = append(first, i)
		} else {
			rest = append(rest, i)
		}
	}
	if len(first) == 0 {
		return nil, false
	}
	sort.SliceStable(first, func(x, y int) bool {
		return cands[first[x]].cost.total() < cands[first[y]].cost.total()
	})
	try := append(first, rest...)
	priced := append([]*planCandidate(nil), cands...)
	for k, i := range try {
		cut := 0
		for _, j := range try[:k] {
			cut += cands[j].cuts[cands[i].card.InstanceID]
		}
		if cut == 0 {
			continue
		}
		c := *cands[i]
		c.cost.generic = max(0, c.cost.generic-cut)
		priced[i] = &c
	}
	if !planFeasible(s.base, priced, try, mask, scratch) {
		return nil, false
	}
	return try, true
}
