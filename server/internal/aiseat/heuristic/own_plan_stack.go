package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// own_plan_stack.go is Config.CastWaitsForOwnPlan (#10269): a cast made
// in response to the bot's own spell waits when its mana is the turn
// plan's next member's.
//
// judged151, seed 15150502, round 9 (`judged-5bb523e0-1529-s1`): the plan
// was Night's Whisper → Disa the Restless (+9.31), with seven sources
// left after the Whisper for Disa's {4}{B}{R}{G}, one Swamp the only
// black. With the Whisper on the stack the bot cast Suffer the Past for
// X=2 (+1.50) and paid with that Swamp. Disa was never castable again
// that turn.
//
// The window is castWaitsForOwnStack's: only the bot's own items are on
// the stack, so nothing waits to be answered, and priority comes back
// once they resolve (CR 117.3b) with the same cast on offer, where the
// turn plan weighs it against Disa for the same mana. A cast waits when:
//
//   - the plan remembered for this phase (tax.go's planTail, with
//     Config.PlanWeighTaxes) has a next member that the open mana, with
//     the stack's own members' mana, pays now, and the cast's mana would
//     leave it unpayable (planMemberStrandedBy, the test an opponent's
//     tax gets and face_up_plan.go's flip gets);
//   - the cast is not that member itself;
//   - the cast is priced at or below that member.
//
// The plan is remembered by the window that chose it, so a policy that
// starts at the response window (a frozen strength position) has no plan
// to keep and nothing changes there.

// castStrandsOwnPlan reports whether cast m waits for the bot's own stack
// because it would strand the plan's next member (see the file comment).
// The caller has checked that every stack item is the bot's own.
func (p *Policy) castStrandsOwnPlan(st *state, m legal.Move) bool {
	if !p.cfg.CastWaitsForOwnPlan || m.Kind != legal.KindCast || st.view == nil || !st.myTurn {
		return false
	}
	cost, ok := p.moveCost(st, m)
	if !ok || cost.total() == 0 {
		return false
	}
	next := p.planMemberStrandedBy(st, cost)
	if next == nil || next.id == castID(m) {
		return false
	}
	v, ok := st.moveValue(m)
	return ok && v <= next.value
}
