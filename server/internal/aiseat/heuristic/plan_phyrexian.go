package heuristic

import (
	"context"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// plan_phyrexian.go — #7495: the turn plan weighs a Phyrexian symbol's
// life against the spell its mana then casts.
//
// The enumerator offers a Phyrexian card twice: paid with mana, and
// with every symbol paid in life (legal's allLifePayment, its mana cost
// stamped without those symbols). planEligible keeps every cast that
// costs life out of the plan, so the plan never saw the second, and one
// move at a time the all-mana payment always wins (costValue withholds
// the life payoff). tap22 logged 708 auto-tapped Phyrexian casts: life
// was paid only when mana could not pay. At 40 life with one Island,
// Gitaxian Probe took the Island over a held one-drop.
//
// With Config.PlanPhyrexianLife, planTurn searches again once for each
// card whose all-life cast is on offer, with that cast standing in for
// the card's mana one. The life cast's own value (valueOf, life priced
// by LifeCostValue) is what the set pays for it, so the plan takes the
// life only when the spell its mana casts is worth more than the life.
// Only a cast whose one other cost is that life, and only while paying
// it leaves the seat at or above phyrexianLifeFloor, as valueOf has it.

// phyrexianLifeCast reports whether m is a cast whose only cost beyond
// mana and the card is life paid for Phyrexian symbols, leaving the
// bot at or above the floor.
func (st *state) phyrexianLifeCast(m legal.Move) bool {
	if m.Kind != legal.KindCast || m.Cost == nil {
		return false
	}
	c := m.Cost
	if c.PhyrexianLife <= 0 || c.Life != c.PhyrexianLife || c.TargetTaxLife != 0 ||
		c.Loyalty != 0 || len(c.Counters) > 0 || c.Hand > 0 || c.Energy > 0 || c.Exert {
		return false
	}
	if st.myLife()-c.Life < st.lifeBar(phyrexianLifeFloor) {
		return false
	}
	return !paramsSet(m.Params, without(nonManaCastKeys, "phyrexian_life"))
}

// phyrexianLifeAlts is, for each card with an all-life cast on offer,
// the best such cast as a plan candidate, in move order.
func (p *Policy) phyrexianLifeAlts(st *state, moves []legal.Move, vals []float64) []*planCandidate {
	byCard := map[string]*planCandidate{}
	var order []string
	for i := range moves {
		m := moves[i]
		if !st.phyrexianLifeCast(m) || p.holdsRemoval(st, m) || p.holdsNinja(st, m) {
			continue
		}
		cp := decode[castParams](m.Params)
		card := st.castSource(cp.InstanceID)
		if card == nil {
			continue
		}
		if p.planRefused(vals[i]) {
			continue // #10362 (plan_refused.go)
		}
		if c := byCard[card.InstanceID]; c != nil && c.value >= vals[i] {
			continue
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok {
			continue
		}
		if byCard[card.InstanceID] == nil {
			order = append(order, card.InstanceID)
		}
		byCard[card.InstanceID] = &planCandidate{index: i, move: m, card: card, value: vals[i], cost: cost}
	}
	out := make([]*planCandidate, 0, len(order))
	for _, id := range order {
		out = append(out, byCard[id])
	}
	return out
}

// phyrexianPlan is planTurn's search again with each all-life cast in
// place of its card's mana cast, kept when it is worth more than best
// (ok false when best is no plan). It returns best when none is.
func (p *Policy) phyrexianPlan(ctx context.Context, st *state, moves []legal.Move, vals []float64, best turnPlan, ok bool) (turnPlan, bool) {
	if !p.cfg.PlanPhyrexianLife {
		return best, ok
	}
	return p.planWithAlts(ctx, st, moves, vals, p.phyrexianLifeAlts(st, moves, vals), best, ok)
}

// planWithAlts is planTurn's search again once for each cast in alts,
// standing in for its card's own candidate, kept when a set that holds it
// is worth more than best (ok false when best is no plan).
func (p *Policy) planWithAlts(ctx context.Context, st *state, moves []legal.Move, vals []float64, alts []*planCandidate, best turnPlan, ok bool) (turnPlan, bool) {
	for _, alt := range alts {
		if ctx.Err() != nil {
			break
		}
		base := p.eligibleCasts(st, moves, vals)
		same, swapped := false, false
		for i, c := range base {
			if c.card.InstanceID == alt.card.InstanceID {
				same, swapped = c.index == alt.index, true
				base[i] = alt
			}
		}
		if !swapped {
			base = append(base, alt)
		}
		if same || len(base) < 2 {
			continue
		}
		pl, found := p.searchPlan(ctx, st, p.rankCandidates(st, base))
		if !found || len(pl.members) < 2 || !pl.hasMember(alt.index) {
			continue
		}
		if !ok || pl.value > best.value+planEpsilon {
			best, ok = pl, true
		}
	}
	return best, ok
}

// hasMember reports whether the plan casts move index i.
func (pl turnPlan) hasMember(i int) bool {
	for _, c := range pl.members {
		if c.index == i {
			return true
		}
	}
	return false
}
