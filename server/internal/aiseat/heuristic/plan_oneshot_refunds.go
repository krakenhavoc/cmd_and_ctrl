package heuristic

// plan_oneshot_refunds.go is Config.PlanOneShotRefunds (#7628): a
// Treasure may help pay for a spell that untaps at least the mana it
// costs.
//
// The plan's mana model leaves one-shot mana out (ADR 0136, "Out of
// scope"), so with every land tapped and a Mind Stone and a Treasure
// open it saw one {C}. Frantic Search, {1}{U} under Archmage of Runes,
// looked unpayable although the engine offered it, and the bot spent the
// Treasure's blue on Rapid Hybridization. That stranded the Search,
// whose three lands pay for the Hybridization and two mana more
// (judged-8dd0799e-1488-s1).
//
// The scope line stands everywhere else. One-shot mana is counted only
// for the payment of one spell with a landRefund, and only when:
//
//   - the plan cannot pay for the set without it;
//   - that spell goes first, so nothing else is paid with a one-shot;
//   - the lands sure to come back (refundWalk.untap) are at least as many
//     as its whole cost, so the turn has no less mana after it than
//     before, the one-shot included.
//
// One that also discards never goes ahead of a sweep in the set, for
// paidSweeps' reason.

// oneShotMana is the mana of the bot's untapped noncreature, nonland
// permanents that are sacrificed for it at no other cost (a Treasure, a
// Lotus Petal). It is nil unless a candidate untaps lands. A permanent
// that also makes mana for a tap alone is manaAvailable's.
func (p *Policy) oneShotMana(st *state, cands []*planCandidate) []manaUnit {
	if !p.cfg.PlanOneShotRefunds {
		return nil
	}
	refunds := false
	for _, c := range cands {
		refunds = refunds || c.refund != nil
	}
	if !refunds {
		return nil
	}
	return p.oneShotUnits(st)
}

// oneShotUnits is oneShotMana's mana, whatever the candidates: one unit
// for each mana a permanent sacrificed at no other cost makes.
func (p *Policy) oneShotUnits(st *state) []manaUnit {
	mm := p.manaModel(st)
	var out []manaUnit
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Tapped || isCreature(c) || isLand(c) {
			continue
		}
		if _, ok := manaSourceOf(c, mm); ok {
			continue
		}
		var best []manaUnit
		for k := range c.ManaAbilities {
			ab := c.ManaAbilities[k]
			if !ab.SacrificeCost || ab.LifeCost > 0 || len(ab.Restrictions) > 0 {
				continue
			}
			// Free but for the sacrifice: manaSourceOf's own test of the
			// row's other costs, asked as if it only tapped.
			ab.SacrificeCost, ab.TapCost = false, true
			row := *c
			row.ManaAbilities = append(row.ManaAbilities[:0:0], ab)
			if src, ok := manaSourceOf(&row, mm); ok && src.input == 0 && len(src.units) > len(best) {
				best = src.units
			}
		}
		out = append(out, best...)
	}
	return out
}

// oneShotRefunded is s.refunded for a set that only one-shot mana starts:
// the member that untaps lands, paid with it, and then the rest from what
// is left and what came back. It returns the order that paid.
func (s setSearch) oneShotRefunded(cands, plain []*planCandidate, order []int, mask uint, scratch []manaUnit) (uint, []int, bool) {
	if len(s.oneShot) == 0 {
		return 0, nil, false
	}
	for _, i := range order {
		bit := uint(1) << i
		c := cands[i]
		if mask&bit == 0 || c.refund == nil || (c.discards && holdsSweep(cands, mask&^bit)) {
			continue
		}
		if _, ok := newRefundWalk(cands, []int{i}).pay(append([]manaUnit(nil), s.base...), c, nil); ok {
			continue // refunded has tried it without a one-shot
		}
		first := []int{i}
		var later []manaUnit
		for _, j := range order {
			if j != i && mask&(1<<j) != 0 {
				first = append(first, j)
				later = append(later, cands[j].cost.colored...)
			}
		}
		pay := func(spend []manaUnit) (*refundWalk, []manaUnit, bool) {
			w := newRefundWalk(cands, []int{i})
			left, ok := w.pay(append(append([]manaUnit(nil), s.base...), spend...), c, later)
			return w, left, ok
		}
		// Only the one-shots it needs: with any of them left out it can't
		// be paid, so none is left over for another member.
		spend := s.oneShot
		if _, _, ok := pay(spend); !ok {
			continue
		}
		for k := len(spend) - 1; k >= 0; k-- {
			fewer := append(append([]manaUnit(nil), spend[:k]...), spend[k+1:]...)
			if _, _, ok := pay(fewer); ok {
				spend = fewer
			}
		}
		w, left, _ := pay(spend)
		kept := len(left)
		left = w.untap(left, c, later)
		if len(left)-kept < c.cost.total() {
			continue
		}
		rest := s
		rest.base = left
		if held, ok := rest.feasible(plain, first, mask&^bit, scratch); ok {
			return held, first, true
		}
	}
	return 0, nil, false
}

// holdsSweep reports whether a candidate in mask is a declared sweep.
func holdsSweep(cands []*planCandidate, mask uint) bool {
	for i, c := range cands {
		if mask&(1<<i) != 0 && c.sweep {
			return true
		}
	}
	return false
}
