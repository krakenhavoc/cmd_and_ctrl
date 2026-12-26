package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// push_fodder.go is #8500's Config.PushSparesPower: the attackers an
// all-in kill feeds to the seat's blockers are its smallest.
//
// PushLeastPower (push_least.go, #6773) charges an attacker in the push
// for the damage it deals past the kill, so the one that just makes the
// kill goes and the bigger ones are left for a second kill. It charged
// nothing to an attacker that adds no damage at all: one the seat's
// blockers soak up. A seat on 1 life behind three chump blockers needs
// four attackers, and the first three each add 0, so they tied at
// LethalBonus and the first one offered went. In bot187's seed 1872
// (round 11, seat 2) that was Deekah, Fractal Theorist (3/3) beside four
// 1/1 Fractals. Four 1/1s killed the seat on 1; Deekah, two 3/3 and two
// 2/2 Fractals and Niv-Mizzet (5/5, flying) were left, enough to kill the
// seat on 8 behind three ground blockers (5 in the air and the two
// smallest unblocked). With Deekah spent on the first seat, the rest came
// up 1 short, and that seat lived.
//
// With the switch on, an attacker that doesn't reach past the kill is
// also charged PushOverkill for each point of its power the kill does not
// use: its combat damage less the damage it adds. A 1/1 soaked up by a
// chump blocker costs 1 point and a 3/3 costs 3, so the 1/1 goes. The
// charge is a tie-break between attackers that all make the kill: it is
// a few hundredths against LethalBonus, and an attacker that adds damage
// the seat still needs gains more than its charge.

// idlePowerCharge is what PushSparesPower charges atk, which adds gain
// to a push that still falls short of (or just makes) the kill.
func (p *Policy) idlePowerCharge(atk *protocol.CardView, gain int) float64 {
	if !p.cfg.PushSparesPower {
		return 0
	}
	idle := combatDamage(atk) - max(gain, 0)
	if idle <= 0 {
		return 0
	}
	return p.overkillCharge(idle)
}
