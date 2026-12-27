package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_life_joined.go is Config.JoinSweepLifeLoss (#9044): the life a sweep
// costs to cast and the life its deaths take from the bot are one loss.
//
// xLifeSweepCost (#6711), costValue, sweepDrainCost (#6712) and
// sweepOwnDeathCost (#8441) each price their part from the bot's full life.
// LifeCostValue grows with how low the payment takes the bot, so the parts
// priced apart come to less than the whole. In judged111's seed 11110203,
// round 8, the bot on 18 paid 9 for a Toxic Deluge whose deaths drained 6:
// charged 2.0, where going from 18 to 3 costs 11.6. And 9 + 6 at 14 life was
// not refused, since neither part alone kills.
//
// With the switch on, a move that pays life for its sweep and whose deaths
// take more pays the difference on top of what the parts charge, so nothing
// is charged twice, and it is refused when the whole leaves the bot below
// LifeFloor. A sweep that pays no life, and one whose deaths take none, keep
// their price.

// joinedSweepLife is what a move owes besides what its parts already
// charge: paid is each part of its cost in life, and lost each loss its
// sweep's deaths declare. It reports whether the move must be refused.
func (p *Policy) joinedSweepLife(st *state, paid, lost []int) (float64, bool) {
	if !p.cfg.JoinSweepLifeLoss {
		return 0, false
	}
	life := st.myLife()
	var apart float64
	sum := func(parts []int) int {
		n := 0
		for _, part := range parts {
			if part > 0 {
				n += part
				apart += st.w.LifeCostValue(life, part)
			}
		}
		return n
	}
	pays, loses := sum(paid), sum(lost)
	if pays == 0 || loses == 0 {
		return 0, false
	}
	if life-pays-loses < p.cfg.LifeFloor {
		return 0, true
	}
	return st.w.LifeCostValue(life, pays+loses) - apart, false
}

// castSweepLife is joinedSweepLife for cast m of card, whose purpose is ps:
// the X paid in life that xLifeSweepCost charges and the life in the move's
// declared cost, against the drains and the bot's own death losses.
func (p *Policy) castSweepLife(st *state, m legal.Move, card *protocol.CardView, cp castParams, ps purposeSet) (float64, bool) {
	if !p.cfg.JoinSweepLifeLoss || !p.cfg.PriceSweeps || len(ps.sweeps) == 0 {
		return 0, false
	}
	paid := []int{moveLife(m)}
	if p.chargesXLife(card, cp) {
		paid = append(paid, cp.XValue)
	}
	var lost []int
	if p.cfg.PriceSweepDrains {
		lost = append(lost, st.sweepDrainLoss(ps.sweeps, cp.XValue, ps.sweepSpares, p.cfg.DrainOthersOnly))
	}
	if p.cfg.PriceSweepOwnDeathLoss {
		lost = append(lost, st.sweepOwnDeathLoss(ps.sweeps, cp.XValue, ps.sweepSpares))
	}
	return p.joinedSweepLife(st, paid, lost)
}

// moveLife is the life in m's declared cost, which costValue charges.
func moveLife(m legal.Move) int {
	if m.Cost == nil {
		return 0
	}
	return m.Cost.Life
}
