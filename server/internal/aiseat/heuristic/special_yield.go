package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// special_yield.go is Config.SpecialYieldsToRamp (#3615 judged46): a
// special action that costs mana waits for the mana source it can't be
// paid beside.
//
// Suspend, foretell and plot are priced at a flat SpecialActionValue
// (moves.go), whose doc says the action is for mana the seat has nothing
// better to do with. A mana rock cast early is priced by its ramp
// premium, which on round 2 can be below that flat price: with two lands,
// Swamp and Island, mkc-revenant-recon suspended Watcher of Hours for
// {1}{U} (+1.00) over Arcane Signet (+0.80) (seed 7545605, round 2,
// `judged-08c59e3d-157-s0`). The Watcher arrives six turns later either
// way; the Signet a turn late costs a mana every turn after. Across
// judged46's 80 games, 11 of 17 suspends were taken with a positive cast
// on offer.
//
// With the switch on, in the bot's own main phase with an empty stack, a
// suspend, foretell or plot that costs mana is priced just below the best
// mana source cast on offer (a cast with a ramp premium) that clears the
// window's bar, when the mana the bot has open cannot pay for both. The
// rock goes first; the action is offered again afterwards and is taken if
// the mana is still there. When both fit, nothing changes.

// specialYieldGap is how far below the mana source the action is priced.
const specialYieldGap = 0.05

// yieldingSpecials are the special actions priced at the flat
// SpecialActionValue that trade this turn's mana for a later cast.
var yieldingSpecials = map[string]bool{"suspend": true, "foretell": true, "plot": true}

// specialYield is moves[i]'s price under the switch, when it yields to a
// mana source cast: the price, the reason's suffix, and true.
func (p *Policy) specialYield(st *state, moves []legal.Move, i int, v, threshold float64) (float64, string, bool) {
	if !p.cfg.SpecialYieldsToRamp || !st.sorcerySpeed || moves[i].Kind != legal.KindSpecialAction {
		return 0, "", false
	}
	sp := decode[specialActionParams](moves[i].Params)
	if !yieldingSpecials[sp.Kind] {
		return 0, "", false
	}
	cost, ok := st.specialActionCost(moves[i])
	if !ok || cost.total() == 0 {
		return 0, "", false
	}
	open := len(st.manaAvailable(p.manaModel(st)))
	rock, rockVal := "", 0.0
	for j := range moves {
		if j == i || moves[j].Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](moves[j].Params)
		card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
		if card == nil || p.rampPremium(st, card) <= 0 {
			continue
		}
		cc, ok := st.planCastCost(moves[j], card, cp)
		if !ok || cc.total()+cost.total() <= open {
			continue
		}
		cv, _ := p.valueOf(st, moves[j])
		if cv <= threshold || cv <= rockVal {
			continue
		}
		rock, rockVal = card.Name, cv
	}
	if rock == "" || v < rockVal {
		return 0, "", false
	}
	return rockVal - specialYieldGap, fmt.Sprintf(" (after %s, which the mana can't pay beside it)", rock), true
}
