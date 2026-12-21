package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// life_proxy.go is #7117's two switches on the life an activation pays.
//
// costValue (moves.go) prices a life payment as LifePayoff a point (the
// proxy for a payoff the row does not declare) less LifeCostValue (the
// real price, quadratic below DangerLife). A row whose purpose already
// prices its payoff collected the proxy on top: m3c-tricky-terrain's
// Staff of Compleation, "{T}, Pay 4 life: Draw a card", scored +2.12 (a
// 1.20 draw, +1.40 proxy, −0.48 price) at 37, 31, 24 life and with
// about 37 power across the table (54503 A, 54508 A, round data22): each
// seat paid 8 life for two cards and died at 8.
//
// Config.LifeProxyUndeclaredOnly takes the proxy back off an activation
// whose row's purpose this Config prices (a draw, a token, a search):
// the life is then charged as a cost only. #6713's untap-all-lands row
// keeps its own price (life_buys.go).
//
// Config.LifeChargeReadsAttack charges the same rows' life at what it
// costs after the biggest attack an opponent can make (its power, half
// of the non-evasive part blocked when the bot has creatures, as
// lethalAttackReach reads it): LifeCostValue at life less that reach,
// when that is dearer. A payment that leaves the bot inside one
// opponent's swing is priced in the danger zone it will be in.

// declaredLifeCharge is what #7117's switches take off move m's value,
// a positive number, or 0.
func (p *Policy) declaredLifeCharge(st *state, m legal.Move) float64 {
	if (!p.cfg.LifeProxyUndeclaredOnly && !p.cfg.LifeChargeReadsAttack) || m.Cost == nil || m.Cost.Life <= 0 || st.myEval == nil {
		return 0
	}
	if m.Kind != legal.KindActivate || (p.cfg.PriceLifeBuys && untapLandsMove(st, m)) {
		return 0
	}
	cp := decode[activateParams](m.Params)
	pv := rowPurpose(st.bf[cp.SourceCardID], cp.AbilityIndex)
	if pv == nil {
		return 0
	}
	var ps purposeSet
	ps.add(pv)
	if !p.purposePriced(ps) {
		return 0
	}
	var charge float64
	if p.cfg.LifeProxyUndeclaredOnly {
		charge += p.cfg.LifePayoff * float64(max(m.Cost.Life-m.Cost.PhyrexianLife-m.Cost.TargetTaxLife, 0))
	}
	if p.cfg.LifeChargeReadsAttack {
		life := st.myEval.Life
		if reach := st.maxAttackReach(); reach > 0 {
			if extra := st.w.LifeCostValue(life-reach, m.Cost.Life) - st.w.LifeCostValue(life, m.Cost.Life); extra > 0 {
				charge += extra
			}
		}
	}
	return charge
}

// maxAttackReach is the most damage one opponent's creatures deal the
// bot in an attack, half of the non-evasive power blocked when the bot
// has creatures (lethalAttackReach's reading).
func (st *state) maxAttackReach() int {
	if st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	t := st.table()
	best := 0
	for _, o := range st.opps {
		s := t.Of(o.ID)
		if s == nil {
			continue
		}
		reach := s.Power
		if st.myEval.CreatureCount > 0 {
			reach = s.EvasivePower + (s.Power-s.EvasivePower)/2
		}
		best = max(best, reach)
	}
	return best
}
