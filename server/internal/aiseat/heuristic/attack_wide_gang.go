package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_wide_gang.go is Config.WideFindsGangKill: the wide swing's
// model of the defender (wideValue, attack_wide.go) sees a gang block.
//
// wideValue answers a swing one blocker to one attacker, each blocker in
// front of the attacker where it gains most. A gang that kills an
// attacker no one blocker could stop is never looked for. In seed
// 7575205 (round 14) the bot sent Yuma, Proud Protector (6/6, its
// commander) and Rumbleweed (8/8) at a seat on 16 with two untapped
// Phyrexian Golems (3/3, first strike from Blade Splicer), two Wingmate
// Rocs and a Cat Bird: "a swing of 2 at a seat with fewer blockers, 14
// through". The Golems double-blocked Yuma and killed it in the
// first-strike step for nothing. Seed 7575406 (round 7) sent Hazel of
// the Rootbloom (3/5) at a seat whose two blockers together dealt it 7
// and lived. The race already reads these gangs (race_gang.go,
// RaceFindsGangKill and RaceFirstStrikeGang); the wide swing did not.
//
// With the switch on, after the one-to-one blocks, each attacker the
// model leaves unblocked is tried from the one worth most down
// (attackerWorth, the commander's tax included). anchoredGang finds the
// cheapest group of the blockers still free that kills it for less than
// it is worth: one that lives through its damage alone with the others
// joining, or first strikers that kill it before it deals damage. The
// defender makes that block when it gains by it on the same scale the
// one-to-one blocks use: the damage stopped on its life curve and the
// attacker killed, less the blockers it loses. The swing is then
// charged the attacker and credited the blockers that die.

// wideGangs blocks unblocked attackers of swing with gangs of the unused
// blockers, marking used and blocked, and returns what that changes the
// swing's value by. With lossless, only gangs that lose no blocker
// (attack_wide_regang.go).
func (p *Policy) wideGangs(st *state, def *SeatEval, swing, unpumped, blockers []*protocol.CardView, used, blocked []bool, lossless bool) float64 {
	if !p.cfg.WideFindsGangKill {
		return 0
	}
	v := 0.0
	for _, ai := range st.byWorth(swing) {
		if blocked[ai] {
			continue
		}
		a := swing[ai]
		var free []*protocol.CardView
		var at []int
		for bi, b := range blockers {
			if !used[bi] {
				free, at = append(free, b), append(at, bi)
			}
		}
		if len(free) < 2 {
			break
		}
		// #8490 (Config.MenaceGangJoins): a menace attacker one blocker
		// kills gets a second.
		gang := p.anchoredGang(st, def, a, free, p.cfg.MenaceGangJoins, p.cfg.GangWithoutSurvivor)
		if len(gang) < 2 {
			// One blocker alone is the one-to-one matching's.
			continue
		}
		have := make([]*protocol.CardView, len(gang))
		for i, gi := range gang {
			have[i] = free[gi]
		}
		lost := 0.0
		dead := st.losses(a, have)
		if lossless && len(dead) > 0 {
			continue
		}
		for _, b := range dead {
			lost += p.tradedBlockerLoss(st, b, st.w.CombatValue(b))
		}
		killed := p.wideLoss(st, unpumped[ai])
		if float64(combatPower(a))*st.w.MarginalLife(def.Life)+killed-lost <= 0 {
			continue
		}
		for _, gi := range gang {
			used[at[gi]] = true
		}
		blocked[ai] = true
		v += lost - killed
	}
	return v
}
