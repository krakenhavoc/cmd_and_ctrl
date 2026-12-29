package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// chip_held_pick.go — Config.BestPickTakesChipHold (#10086, bot321's
// removal-target audit).
//
// HoldThroughChip (hold_chip_attack.go) sets aside a removal cast at an
// attacker whose hit costs the bot little, so the card waits for a better
// window. It does not set aside a weaker pick of the same card when the
// card has a better held pick (bestPickOf), and atBestPick then moves that
// weaker cast to the held pick. atBestPick knows only the casts
// hold_removal.go holds, so the pick the chip hold set aside, priced above
// both, was never the pick. Seed 3211209 (curated table 3, turn 6,
// declare attackers): orzhov-aristocrats (heuristic3, 37 life)
// cast Infernal Grasp at Sai, Master Thopterist (+2.52), moved to Walking
// Ballista at home (+5.86), while Chief of the Foundry (+11.26), the lord
// of the five artifact creatures attacking it, was the chip hold's.
//
// The card is spent in this window either way, so it goes at the best pick
// the chip hold set aside when that is priced more than HeldPickMargin
// above the decision's.

// atChipHeldBest moves decision d, a cast, to the cast of the same card
// that the chip hold set aside and that is priced more than HeldPickMargin
// above d's. A plan member at d's move is moved with it.
func (p *Policy) atChipHeldBest(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, []aiseat.PlanMember) {
	if !p.cfg.BestPickTakesChipHold || !p.cfg.HoldThroughChip || d.Index < 0 || d.Index >= len(moves) || len(st.generalVals) != len(moves) {
		return d, plan
	}
	m := moves[d.Index]
	if m.Kind != legal.KindCast {
		return d, plan
	}
	cp := decode[castParams](m.Params)
	for _, t := range cp.Targets {
		// A pick in combat with the bot is weighed by atBestPick's ratio
		// (BestPickInCombat), unless it is a chip attacker itself.
		if t.Kind == "card" && st.inCombatWithMe(t.ID) && !p.chipAttacker(st, t.ID, p.cfg.PassThreshold) {
			return d, plan
		}
	}
	id := cp.InstanceID
	best, bestVal := -1, st.generalVals[d.Index]+HeldPickMargin
	for k := range moves {
		if k == d.Index || moves[k].Kind != legal.KindCast || st.generalVals[k] <= bestVal {
			continue
		}
		// Only a pick the chip hold alone set aside: hold_removal.go's are
		// atBestPick's.
		if decode[castParams](moves[k].Params).InstanceID != id || p.holdsRemoval(st, moves[k]) || !p.holdsThroughChip(st, moves[k], st.generalVals[k]) {
			continue
		}
		best, bestVal = k, st.generalVals[k]
	}
	if best < 0 {
		return d, plan
	}
	for k := range plan {
		if plan[k].Index == d.Index {
			plan[k].Index, plan[k].Label = best, moves[best].Label
		}
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s; at the pick the chip hold kept (+%.2f)", d.Reason, bestVal)}, plan
}
