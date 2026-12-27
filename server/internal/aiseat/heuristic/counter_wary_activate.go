package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// counter_wary_activate.go is Config.CounterHoldActivatesLoyalty
// (#8619): a key spell held for a later turn (counter_wary.go, ADR 0246)
// no longer takes the turn's loyalty activations with it.
//
// counterWary's hold looks for another cast to make in the key spell's
// place, and passes when there is none. A loyalty ability is no cast, so
// it was never the alternative: the pass ended the main phase with every
// walker unused, and a loyalty ability can be activated only in that
// window (CR 606.3). In seed 2051103 (bot205) heuristic1 held The
// Eternal Wanderer against a 67% counter risk on turns 14, 15, 16, 18 and
// 19, and each time passed with Oko, Thief of Crowns' +1 (up to +7.66),
// Karn, the Great Creator's +1 (+1.10) and Teferi, Time Raveler's +1
// (+0.90) on offer. No counterspell answers an activation, so the risk
// the hold plays around does not bear on it.
//
// With the switch on, a hold that would pass takes the best loyalty
// activation priced over PassThreshold first; the next window asks the
// hold again, so each walker is used in turn before the pass.

// counterHoldLoyalty is the loyalty activation the switch makes in place
// of counterWary's pass, if any: d is the held key spell's move and why
// the reason's hold clause.
func (p *Policy) counterHoldLoyalty(st *state, moves []legal.Move, d int, why string) (aiseat.Decision, bool) {
	if !p.cfg.CounterHoldActivatesLoyalty || len(st.generalVals) != len(moves) {
		return aiseat.Decision{}, false
	}
	best, bestVal := -1, p.cfg.PassThreshold
	for j := range moves {
		m := moves[j]
		if j == d || m.Kind != legal.KindActivate || m.Cost == nil || m.Cost.Loyalty == 0 {
			continue
		}
		if v := st.generalVals[j]; v > bestVal {
			best, bestVal = j, v
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s: %s first (+%.2f)", why, moves[best].Label, bestVal)}, true
}
