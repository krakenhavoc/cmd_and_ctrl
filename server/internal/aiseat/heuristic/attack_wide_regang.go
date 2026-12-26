package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_wide_regang.go is Config.WideGangBeforeBlocks (#8497): the wide
// swing's model of the defender (wideValue, attack_wide.go) may make its
// gang blocks before its one-to-one blocks.
//
// wideValue matches one blocker to one attacker first, greedily by gain,
// and only then looks for gangs among the blockers left over
// (attack_wide_gang.go). A one-to-one block that gains little can take a
// blocker a gang needed. Seed 178117 (game 8), turn 4: Bello, Bard of the
// Brambles (3/3, the commander) and Devilish Valet (1/3) went at two
// first-strike Prosperous Bandits (2/2 and a 1/1 token copy) as "a swing
// of 2, 3 through". The model put the 2/2 in front of the Valet, where it
// kills nothing and stops 1 damage, so the 1/1 alone was left for the
// gang that kills Bello in the first-strike step. Both Bandits blocked
// Bello, and it died without dealing damage.
//
// With the switch on, the model also answers the swing with its free
// gangs first: those that kill an attacker and lose no blocker, as two
// first strikers that kill before damage, or a gang whose attacker's
// damage kills none of it. Then one to one with the rest, then the other
// gangs. The defender keeps whichever answer gains it more on the scale
// both passes use: the damage it stops on its life curve and the
// attackers it kills, less the blockers it loses. Only a free gang goes
// before the one-to-one blocks: a gang that trades a blocker for the
// attacker (a 3/3 and a 2/2 on a 2/4, the 2/2 dying) is a block a
// defender who could block safely one to one often doesn't make, and the
// judged positions (judged-3b72ff82-2572-s0, judged-803b5d9b-1387-s1)
// send the attack. Off (the baseline and
// `heuristic-without:WideGangBeforeBlocks`) the one-to-one blocks always
// go first. It reads only the gangs WideFindsGangKill finds, so it does
// nothing with that switch off.

// wideGangFirst is the better, for the defender, of the answer already
// made (worth bv to the swing, blocking blocked) and the one that makes
// its gangs first. It returns that answer's worth to the swing and the
// attackers it blocks.
func (p *Policy) wideGangFirst(st *state, def *SeatEval, swing, unpumped, blockers []*protocol.CardView, bv float64, blocked []bool, oneToOne func(used, blocked []bool) float64) (float64, []bool) {
	if !p.cfg.WideFindsGangKill || len(blockers) < 2 {
		return bv, blocked
	}
	used2, blocked2 := make([]bool, len(blockers)), make([]bool, len(swing))
	gv := p.wideGangs(st, def, swing, unpumped, blockers, used2, blocked2, true)
	if !slices.Contains(blocked2, true) {
		// No gang that loses nothing: the same answer.
		return bv, blocked
	}
	bv2 := gv + oneToOne(used2, blocked2)
	bv2 += p.wideGangs(st, def, swing, unpumped, blockers, used2, blocked2, false)
	if p.wideDefenderGain(st, def, swing, blocked2, bv2) > p.wideDefenderGain(st, def, swing, blocked, bv) {
		return bv2, blocked2
	}
	return bv, blocked
}

// wideDefenderGain is what an answer that blocks blocked and is worth bv
// to the swing gains the defender: the damage it stops on its life curve,
// less what it is worth to the swing (the attackers it kills count
// against the swing, the blockers it loses for it).
func (p *Policy) wideDefenderGain(st *state, def *SeatEval, swing []*protocol.CardView, blocked []bool, bv float64) float64 {
	stopped := 0
	for j, a := range swing {
		if blocked[j] {
			stopped += combatPower(a)
		}
	}
	return float64(stopped)*st.w.MarginalLife(def.Life) - bv
}
