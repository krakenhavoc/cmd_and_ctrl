package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_kills_trample.go is Config.CrackKillsGangTramplers (#8419).
//
// crackBackSwings decides whether one opponent's swing kills the bot
// from crackUnblocked, which lets a trampler through in full unless one
// blocker's toughness covers all of its power. Two blockers that hold it
// together counted for nothing. deadAnywayAttack (#6724, #6791) reads
// that kill: in seed 1572002, round 12, a seat on 5 life with two 5/6
// Tarmogoyfs and eight more creatures home read Ancient Stone Idol's
// 12/12 trample as lethal, swung everything "dead anyway", left the last
// opponent on 1 and died to the Idol on the crack-back.
//
// crackThrough (#6608, Config.CrackBackTrample) already blocks a
// trampler with as many slots as it takes, each blocker absorbing its
// toughness, for the crack-back's eq. With the switch on, an opponent's
// life loss is also read that way, its attackers weighted by their
// power alone, and the smaller of the two reads is the one the kill
// check uses. Poison and commander damage keep crackUnblocked's read.

// gangAbsorbedLoss is lost, the life one opponent's attackers connect
// for against home by crackUnblocked's read, lowered to what gets
// through when home's blockers gang-absorb its tramplers.
func (p *Policy) gangAbsorbedLoss(st *state, theirs, home []*protocol.CardView, lost int) int {
	if !p.cfg.CrackKillsGangTramplers || lost <= 0 || len(home) < 2 {
		return lost
	}
	trampler := false
	for _, a := range theirs {
		if hasKeyword(a, "trample") && !hasKeyword(a, "infect") {
			trampler = true
			break
		}
	}
	if !trampler {
		return lost
	}
	through := crackThrough(st, theirs, home, func(a *protocol.CardView) float64 {
		if hasKeyword(a, "infect") {
			return 0
		}
		return float64(max(combatPower(a), 0) * st.crackHitTimes(a)) // #10114
	})
	return min(lost, int(math.Ceil(through-1e-6)))
}
