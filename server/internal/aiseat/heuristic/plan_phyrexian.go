package heuristic

import (
	"context"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// plan_phyrexian.go is #7495's Config.PlanPhyrexianLife: the turn plan
// (plan.go) pays a cast's Phyrexian symbols with life when the mana that
// saves casts another spell this turn.
//
// The enumerator offers a Phyrexian cast twice, once with every symbol
// paid in mana and once with every symbol paid in life (legal's
// allLifePayment, CR 107.4f). The life payment is a pure price, so alone
// it always scores below the mana one, and a plan member had to cost only
// mana. The bot therefore never paid the life while mana could pay (0 of
// 708 casts in tap22's audit): at 40 life Gitaxian Probe took the only
// Island over a held Ascendant Spirit.
//
// The plan is now searched again with such casts at their life payment.
// The new set is taken when it is worth more than the
// best line without it by the pass bar, the life already charged, so what
// the life buys is a cast the bot makes in the next window rather than one
// it would leave in hand. The payment never takes the bot below
// phyrexianLifeFloor.

// lifePaidSibling is candidate c cast with its Phyrexian symbols paid in
// life, and the life that costs. Nil when no such move is on offer or its
// other costs are not the plan's (planEligible).
func (p *Policy) lifePaidSibling(st *state, moves []legal.Move, c *planCandidate) (*planCandidate, int) {
	var best *planCandidate
	life := 0
	for i, m := range moves {
		if m.Kind != legal.KindCast || m.Source != c.move.Source || m.Cost == nil || m.Cost.PhyrexianLife == 0 || m.Cost.Life != m.Cost.PhyrexianLife {
			continue
		}
		cost := *m.Cost
		cost.Life, cost.PhyrexianLife = 0, 0
		bare := m
		bare.Cost = &cost
		if !planEligibleBesidesLife(bare) {
			continue
		}
		mana, ok := st.planCastCost(m, c.card, decode[castParams](m.Params))
		if !ok || mana.total() >= c.cost.total() {
			continue
		}
		// The same cast at another price: what the life costs comes off
		// the mana payment's value, whatever a later pass added to it.
		paid, _ := p.valueOf(st, m)
		unpaid, _ := p.valueOf(st, c.move)
		sib := *c
		sib.index, sib.move, sib.cost, sib.value = i, m, mana, c.value+paid-unpaid
		if best == nil || sib.value > best.value {
			best, life = &sib, m.Cost.Life
		}
	}
	return best, life
}

// sharesTarget reports whether a member of the plan names a card that one
// of its life-paid members names too. The set counts both, but the first
// removes the second's target (two Dismembers at one Moltensteel Dragon),
// so the life would buy nothing.
func sharesTarget(members, cands []*planCandidate, paid uint) bool {
	named := map[string]int{}
	for _, c := range members {
		seen := map[string]bool{}
		for _, t := range decode[castParams](c.move.Params).Targets {
			if t.Kind == "card" && !seen[t.ID] {
				seen[t.ID] = true
				named[t.ID]++
			}
		}
	}
	for i, c := range cands {
		if paid&(1<<i) == 0 {
			continue
		}
		for _, t := range decode[castParams](c.move.Params).Targets {
			if named[t.ID] > 1 {
				return true
			}
		}
	}
	return false
}

// maxLifePaidMembers bounds how many casts planWithLife tries at their
// life payment: every combination of them is one more search.
const maxLifePaidMembers = 4

// planWithLife is plan, or the best plan that pays at least one member's
// Phyrexian symbols with life. ok says whether plan is one. Every
// combination is tried, because two payments can be needed together: Act
// of Aggression and Porcelain Legionnaire on five lands.
func (p *Policy) planWithLife(ctx context.Context, st *state, moves []legal.Move, plan turnPlan, ok bool) (turnPlan, bool) {
	if !p.cfg.PlanPhyrexianLife {
		return plan, ok
	}
	type payment struct {
		at, life int
		cand     *planCandidate
	}
	budget := st.myLife() - st.lifeBar(phyrexianLifeFloor)
	bar := 0.0
	if ok {
		bar = plan.value
	}
	var pays []payment
	for i, c := range plan.cands {
		bar = max(bar, c.value)
		if sib, life := p.lifePaidSibling(st, moves, c); sib != nil && life <= budget && len(pays) < maxLifePaidMembers {
			pays = append(pays, payment{i, life, sib})
		}
	}
	bar += p.cfg.PassThreshold
	manaPaid := plan.cands
	for set := 1; set < 1<<len(pays); set++ {
		cands := append([]*planCandidate(nil), manaPaid...)
		var must uint
		life := 0
		for k, pay := range pays {
			if set&(1<<k) != 0 {
				cands[pay.at] = pay.cand
				must |= 1 << pay.at
				life += pay.life
			}
		}
		if life > budget {
			continue
		}
		s := p.planSearch(st, cands)
		s.must = must
		if next, found := p.searchPlan(ctx, s); found && next.value > bar && !sharesTarget(next.members, cands, must) {
			plan, ok, bar = next, true, next.value+planEpsilon
		}
	}
	return plan, ok
}
