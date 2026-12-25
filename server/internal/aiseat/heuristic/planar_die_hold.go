package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// planar_die_hold.go is Config.RollDieBeforeHold (#8102): the free
// planar die is rolled before a hold turns the bot's own main phase
// into a pass.
//
// CR 901.9's first roll of the turn costs {0}, and valueOfPlanarDie
// takes it at the flat special-action price once nothing better is on
// offer. The four hold rewrites (holdPassReasons) pass instead, to keep
// mana up for an instant or a flash card, and the pass threw the turn's
// free roll away: in data85's 24 Planechase games, 19 of the 20 turns
// the bot did not roll ended on such a pass with the {0} die on offer.
// The roll spends none of the held mana, and CR 117.3c gives the seat
// priority again, so the next window decides the hold afresh. A die the
// view prices above {0} is never taken here: valueOfPlanarDie prices it
// below PassThreshold.
//
// Off (the baseline and the arena's `heuristic-without:RollDieBeforeHold`)
// the pass stands, as before.

// rollDieBeforeHold returns the free planar die roll to take before the
// hold pass d, and true, or d and false.
func (p *Policy) rollDieBeforeHold(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.RollDieBeforeHold || !st.sorcerySpeed || !heldPass(moves, d) {
		return d, false
	}
	for i, m := range moves {
		if m.Kind != legal.KindSpecialAction || decode[specialActionParams](m.Params).Kind != "planar_die" {
			continue
		}
		v, _ := p.valueOfPlanarDie(st)
		if v <= p.cfg.PassThreshold {
			return d, false
		}
		return aiseat.Decision{Index: i, Reason: fmt.Sprintf("%s before the hold (+%.2f); %s", m.Label, v, d.Reason)}, true
	}
	return d, false
}
