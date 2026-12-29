package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// payment_float.go is #10089's second case: the mana a payment taps past
// its cost floats and empties at the end of the step (CR 500.4), so a
// bigger X whose extra cost only uses that mana costs nothing more.
//
// In seed 11210108, T4, the bot kicked Thieving Skydiver for X=1 ({2}{U},
// +7.143) from an Island and Thran Dynamo: one {C} floated and emptied.
// X=2 ({3}{U}, +7.133) taps the same two sources with nothing floating,
// and also reaches Simic Signet. stealXWaste (enter_steal_x.go, #8259)
// charged X=2 0.01 for a mana of X its steal did not need, but that mana
// was free.
//
// sourcesSpent is what a payment of a cost taps: the fewest mana the
// bot's untapped sources (and its pool) can pay the cost with. Each
// source adds all its mana at once, so Thran Dynamo is three mana or
// none. A cast's X is then charged by what it taps past the smallest X
// that takes as much, not by its X.

// paymentFloatMaxSources is the most untapped sources sourcesSpent tries
// every subset of; with more it reports nothing.
const paymentFloatMaxSources = 12

// sourcesSpent is the mana the cheapest payment of cost taps: the pool's
// mana plus the fewest whole sources' mana that pays it. ok is false when
// no subset pays it or there are too many sources to try.
func (p *Policy) sourcesSpent(st *state, cost manaCost) (spent int, ok bool) {
	if st.seat == nil || st.view == nil {
		return 0, false
	}
	mm := p.manaModel(st)
	var pool []manaUnit
	for _, run := range st.seat.ManaPool {
		m := colorMask(run.Color)
		if m == 0 || len(run.Restrictions) > 0 {
			continue
		}
		for range run.Count {
			pool = append(pool, m)
		}
	}
	var srcs [][]manaUnit
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Tapped || (isCreature(c) && c.ActivationSick()) {
			continue
		}
		src, found := manaSourceOf(c, mm)
		if !found || src.input > 0 || len(src.units) == 0 {
			continue
		}
		srcs = append(srcs, src.units)
	}
	if len(srcs) > paymentFloatMaxSources {
		return 0, false
	}
	best := -1
	units := make([]manaUnit, 0, len(pool)+3*len(srcs))
	for mask := range 1 << len(srcs) {
		units = append(units[:0], pool...)
		for i, s := range srcs {
			if mask&(1<<i) != 0 {
				units = append(units, s...)
			}
		}
		if len(units) < cost.total() || (best >= 0 && len(units) >= best) {
			continue
		}
		if _, paid := payMana(slices.Clone(units), cost, nil); paid {
			best = len(units)
		}
	}
	return best, best >= 0
}

// xSpentPast is the mana cast m of card at X taps past the same cast at
// base X, for the X tie-break charges (stealXWaste): X-base when the
// payments cannot be modelled, less when the cast at base would float
// mana the bigger X spends. One {X} in the cost is assumed, as a kicker
// {X} has.
func (p *Policy) xSpentPast(st *state, m legal.Move, card *protocol.CardView, cp castParams, base int) int {
	extra := cp.XValue - base
	if card == nil || extra <= 0 {
		return max(extra, 0)
	}
	hi, ok := st.planCastCost(m, card, cp)
	if !ok || hi.generic < extra {
		return extra
	}
	lo := hi
	lo.generic -= extra
	spentHi, ok1 := p.sourcesSpent(st, hi)
	spentLo, ok2 := p.sourcesSpent(st, lo)
	if !ok1 || !ok2 || spentHi < spentLo {
		return extra
	}
	return spentHi - spentLo
}
