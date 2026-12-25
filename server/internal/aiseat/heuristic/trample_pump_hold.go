package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trample_pump_hold.go — #8201: an instant pump that grants trample waits
// for the blocks too.
//
// grantsAnAttack (#6598) lists trample beside haste, flying and menace as
// a keyword that changes who attacks or who can block. Trample changes
// neither: it lets a blocked attacker assign its excess damage to the
// player (CR 702.19b, 702.19c), and that is decided in the combat damage
// step, after blocks. So #7698's HoldInstantPumps let every instant pump
// with trample through, and in bot119's 32 audit games the bot cast
// Overprotect, Brute Strength and Gaea's Gift in its first main phase for
// +0.30 to +1.50, before anyone attacked or blocked, on Goreclaw (whose
// own attack trigger gives it trample) and on creatures that had trample.
//
// With Config.HoldTramplePumps:
//
//   - heldInstantPump holds such a pump as it holds Giant Growth: trample
//     is not a reason to cast before blocks (instantPumpGrantsAnAttack);
//   - in the declare blockers step a pick that is attacking is worth at
//     least what the pump changes in the blocks on the battlefield
//     (pumpAfterBlocks, reaching only that attacker): the damage it now
//     tramples over its blockers, the blockers it now kills and its own
//     survival. pumpAttackGain reads no trample once blockers are declared
//     (#4312), so without this a trampler's pump on a chump-blocked
//     attacker was priced without the damage it puts through.

// instantPumpGrantsAnAttack is grantsAnAttack for heldInstantPump: with
// Config.HoldTramplePumps trample alone is not a reason to pump before
// blocks.
func (p *Policy) instantPumpGrantsAnAttack(pump *protocol.PumpView) bool {
	if !p.cfg.HoldTramplePumps || !slices.Contains(pump.Keywords, "trample") {
		return grantsAnAttack(pump)
	}
	rest := *pump
	rest.Keywords = slices.DeleteFunc(slices.Clone(pump.Keywords), func(k string) bool { return k == "trample" })
	return grantsAnAttack(&rest)
}

// trampleAfterBlocks is what a trample pump on the bot's attacking
// creature c changes in the blocks on the battlefield, under
// Config.HoldTramplePumps; false when that does not apply.
func (p *Policy) trampleAfterBlocks(st *state, c *protocol.CardView, pump *protocol.PumpView) (float64, bool) {
	if !p.cfg.HoldTramplePumps || st.step != "declare_blockers" || c.AttackingTarget == "" ||
		!slices.Contains(pump.Keywords, "trample") {
		return 0, false
	}
	return p.pumpAfterBlocks(st, pump, func(a *protocol.CardView) bool { return a.InstanceID == c.InstanceID }), true
}
