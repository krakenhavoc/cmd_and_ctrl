package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_punisher_push.go is Config.PunisherPushCut (#10353): an all-in
// push the attack-count gate would cut short.
//
// attackPunisherGate (attack_punisher.go) asks about an opponent's
// attack-count trigger only at the attacker that reaches its count. In
// the look46 audit (develop b247a3a9a, seed 46460201, round 8) mono-green
// stompy on 10 declared four attackers "all-in for the kill" at a seat on
// 28 with three blockers. The kill needed a fifth, and
// Config.PunisherSureCrack (#10316) kept it home, since Aurelia, the Law
// Above's five-attacker trigger put the bot in reach of her controller's
// swing. The four swung into the blockers at prices no ordinary attack
// has, and were tapped for the crack-back.
//
// With the switch on, decideAttack asks it before the push starts: a seat
// whose kill needs at least the count of a trigger the gate would refuse,
// with no kill short of it (punisherKillPick's search), is no push, and
// the attackers are priced as ordinary attacks. The gate's refusals are
// read with the whole push gone from home, as it will be when the
// crack-back comes. A push this lets start is not cut later by the sure
// crack's read: the gate leaves it to this one.

// punisherCutsPush reports whether the all-in push at def would be cut at
// an opponent's attack-count trigger before its kill is made.
func (p *Policy) punisherCutsPush(st *state, moves []legal.Move, def *SeatEval) bool {
	if !p.cfg.PunisherPushCut || !p.cfg.AttackPunishers || def == nil || st.myEval == nil || def.CantLoseLife || def.Life <= 0 {
		return false
	}
	_, cands := punisherCands(st, moves, def.ID)
	if len(cands) == 0 {
		return false
	}
	n := st.myAttackers()
	ts, _ := p.punisherThresholds(st, n, n+len(cands))
	going := map[string]bool{}
	for _, c := range cands {
		if !hasKeyword(c, "vigilance") {
			going[c.InstanceID] = true
		}
	}
	gone := func(b *protocol.CardView) bool { return going[b.InstanceID] }
	refused := 0
	for _, t := range ts {
		gifts, _ := st.attackPunishGifts(t)
		if g := gifts[st.me]; g != nil && g.damage > 0 && !st.myEval.CantLoseLife && st.giftsKill(gifts, st.myEval) {
			refused = t
			break
		}
		if p.cfg.PunisherSureCrack && p.punisherSureCrackOf(st, gifts, gone, def) != "" {
			refused = t
			break
		}
	}
	if refused == 0 {
		return false
	}
	if len(cands) > punisherKillCandidates {
		cands = slices.Clone(cands)
		slices.SortStableFunc(cands, func(a, b *protocol.CardView) int { return combatPower(b) - combatPower(a) })
		cands = cands[:punisherKillCandidates]
	}
	first, _ := firstPunisherKill(st, def, cands, refused-n)
	return first == nil
}
