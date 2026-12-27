package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// xlife_sweep.go is Config.PriceXLifeSweeps (#6711): a sweep whose X is
// paid in life is charged that life.
//
// Toxic Deluge ("as an additional cost, pay X life; all creatures get
// -X/-X") declares a sweep of AmountIsX, so the move is priced by what
// -X/-X removes at the move's X. The life is not in the move's declared
// cost (legal.MoveCost.Life counts only fixed and Phyrexian life), and
// pumpXLifeCost charges it only for a pump of X, and only under
// PriceXPumps, so the X was free. The enumerator offers the largest X
// the life allows, life - 1. In the lost games of #3615's round 9 the
// bot paid 20 of its 34 life for a Deluge whose largest toughness on the
// board was 5 (t3, seed 5003), and 7 of its 8 life into an opponent's
// Cauldron of Essence (t3, seed 5006), which then drained it out.
//
// With the switch on, xLifeSweepCost charges the life as costValue
// charges a declared life cost, without the LifePayoff proxy: the life
// buys the sweep, which is priced. A cast that would leave the bot below
// LifeFloor is refused.

// chargesXLife reports whether xLifeSweepCost charges cast cp of card for
// its X: X is paid in life and the purpose declares a sweep of X.
func (p *Policy) chargesXLife(card *protocol.CardView, cp castParams) bool {
	if !p.cfg.PriceXLifeSweeps || cp.XValue <= 0 || !paysXLife(card) {
		return false
	}
	for _, s := range castPurpose(card, cp).sweeps {
		if s.AmountIsX {
			return true
		}
	}
	return false
}

// xLifeSweepCost is what a cast whose X is paid in life and whose
// purpose declares a sweep of X charges for that life, and whether it
// must be refused. Zero, false for every other cast.
func (p *Policy) xLifeSweepCost(st *state, card *protocol.CardView, cp castParams) (float64, bool) {
	if !p.chargesXLife(card, cp) {
		return 0, false
	}
	life := st.myLife()
	if life-cp.XValue < p.cfg.LifeFloor {
		return 0, true
	}
	return st.w.LifeCostValue(life, cp.XValue), false
}
