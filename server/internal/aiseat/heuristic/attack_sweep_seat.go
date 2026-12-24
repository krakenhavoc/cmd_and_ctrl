package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_sweep_seat.go is Config.SweepPicksSeat (#7638): the seat for an
// attacker whose own attack trigger kills creatures of the player it
// attacks.
//
// AttackCountsOwnSweep (attack_sweep.go) prices each seat by what the
// trigger kills there, but a wide swing under way is finished before any
// other attack is priced. judged-eb7fca4d-1025-s3, with the catalog's
// declaration on its row: Regal Leosaur was attacking heuristic2, so
// Scalding Salamander joined it (the whole swing worth +2.06) rather than
// attack heuristic0, where its trigger kills both creatures (+4.50).
//
// With the switch on, a member of the swing not yet declared leaves it for
// another seat when its trigger kills something there and that one attack,
// less its tax and what the member is worth at home, beats the price of
// the whole swing, the members already declared included. What is left of
// the swing is planned again in the next window.
func (p *Policy) sweepSeat(st *state, moves []legal.Move, plan *widePlan) (aiseat.Decision, bool) {
	if !p.cfg.SweepPicksSeat {
		return aiseat.Decision{}, false
	}
	var home []*protocol.CardView
	if p.cfg.AttackKeepsBlockers {
		home = homeBlockers(st)
	}
	best, bestVal, why := -1, plan.value, ""
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || def == nil || def.NoDamage || ap.Target == plan.target || !containsCard(plan.members, atk) ||
			len(p.ownSweepKills(st, ap.Target, []*protocol.CardView{atk})) == 0 {
			continue
		}
		declared, declaredPower := declaredAgainst(st, ap.Target, p.cfg.FocusNeedsValue)
		v, reason := p.attackValue(st, atk, def, declared, declaredPower)
		v -= float64(attackTaxValue(moves[i]))*p.cfg.AttackTaxPenalty + p.keepValue(st, home, atk) +
			p.castManaCost(st, []*protocol.CardView{atk})
		if v > bestVal {
			best, bestVal, why = i, v, reason
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("attack: %s, more than the swing under way (+%.2f)", why, bestVal)}, true
}
