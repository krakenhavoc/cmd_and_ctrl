package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// phase_out.go — #6788: a pick a row phases out (TargetPurpose.PhasesOut,
// Teferi, Master of Time's "−3: Target creature you don't control phases
// out") is priced by the turns it is gone, not as removal.
//
// The −3 declared no purpose, so its pick of an opposing creature was
// priced as removed for good (cardTargetValue). On wide table E (seed
// 9014, second seating, turn 6) Teferi on 3 loyalty took the −3 at a 6/6
// Shredder, Shadow Master: the "removal" outbid the whole planeswalker
// the ability's last counters cost (costValue), Teferi died to CR 704.5i,
// and Shredder phased in on its controller's next untap step
// (CR 702.26a). The blind judge took the +1.
//
// With Config.PricePhaseOut an opposing pick is worth phaseOutShare of
// that removal price, the share of a table's turns it is gone for (from
// now until its controller's untap: at most one round of four seats),
// plus CombatGrant while it is attacking or blocking with damage still to
// come, since a permanent that phases out is removed from combat
// (CR 702.26b). The bot's own pick keeps its ordinary price.

// phaseOutShare is the part of a removal a phase-out is worth.
const phaseOutShare = 0.25

// phaseOutValue prices one permanent pick whose entry declares a
// phase-out. False when it declares none, the pick is the bot's own, or
// it is not on the battlefield.
func (p *Policy) phaseOutValue(st *state, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PricePhaseOut || e == nil || !e.PhasesOut || t.Kind == "player" {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil || c.Controller == st.me {
		return 0, false
	}
	v := phaseOutShare * st.cardTargetValue(p.cfg, c.InstanceID)
	if inCombatNow(st, c) {
		v += p.cfg.CombatGrant
	}
	return v, true
}
