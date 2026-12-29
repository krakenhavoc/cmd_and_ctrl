package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_wide_commander_gang.go: the wide swing's model of the defender
// (wideValue, attack_wide.go) may gang-block the bot's commander before
// its one-to-one blocks, when the blockers that gang loses are cheap
// beside the commander it kills (bot326's commander audit, #3615).
//
// wideGangFirst (attack_wide_regang.go, #8497) lets only a free gang go
// first: one that kills an attacker and loses no blocker. A gang that
// trades a blocker is left until after the one-to-one blocks, so a
// one-to-one block that kills nothing takes a blocker the gang needed,
// and the attacker reads as blocked and alive. Seed 3260110 (otc
// precons), round 22: Gonti, Canny Acquisitor (5/5, cast six times) and a
// Thieving Skydiver went at a 6-life seat with two 4/2 Plant Warrior
// tokens, Omnath, a 5/5 Elemental and Tireless Tracker untapped, "a swing
// of 2 at a seat with fewer blockers, 0 through (+4.73)". The model put
// one Plant Warrior in front of Gonti, where it dies and Gonti lives.
// Both Plant Warriors blocked Gonti, and it went to the command zone with
// its next cast at {14} more. In 48 four-seat precon games, 29 of 216
// commander deaths came while it attacked; this was one of five wide
// swings among them.
//
// So the defender also answers the swing with a gang on each commander
// of the bot's first, then one to one with the rest, then its other
// gangs, and keeps whichever answer gains it most, as wideGangFirst
// does. The gang goes first only when
//
//   - no blocker of the defender's can block the commander alone and
//     live. #8497 kept wideGangFirst to free gangs because a defender
//     that can block safely one to one often doesn't trade a blocker
//     instead; judged-3b72ff82-2572-s0 (Y'shtola, a 2/4, into Tatyova
//     3/3 and a Zombie, Tatyova blocking it safely) stays an attack.
//     Here every blocker for Gonti died to it alone.
//   - the commander it kills, with the recast its death costs
//     (wideLoss), is worth at least commanderGangTradeRatio times the
//     blockers it loses. Two tokens for a commander it is.

// commanderGangTradeRatio is how many times the blockers a commander
// gang loses the commander's death must be worth for the defender to
// make that gang before its one-to-one blocks.
const commanderGangTradeRatio = 1.5

// wideCommanderGangFirst is the better, for the defender, of the answer
// already made (worth bv to the swing, blocking blocked) and the one that
// gang-blocks the bot's commanders first.
func (p *Policy) wideCommanderGangFirst(st *state, def *SeatEval, swing, unpumped, blockers []*protocol.CardView, bv float64, blocked []bool, oneToOne func(used, blocked []bool) float64) (float64, []bool) {
	if !p.cfg.WideFindsGangKill || len(blockers) < 2 {
		return bv, blocked
	}
	used2, blocked2 := make([]bool, len(blockers)), make([]bool, len(swing))
	gv := 0.0
	for _, ai := range st.byWorth(swing) {
		a := swing[ai]
		if !unpumped[ai].IsCommander || unpumped[ai].Owner != st.me {
			continue
		}
		var free []*protocol.CardView
		var at []int
		for bi, b := range blockers {
			if !used2[bi] {
				free, at = append(free, b), append(at, bi)
			}
		}
		if len(free) < 2 {
			break
		}
		if p.safeLoneBlock(st, def, a, free) {
			// The defender can block it one to one and live (#8497).
			continue
		}
		gang := p.anchoredGang(st, def, a, free, p.cfg.MenaceGangJoins, p.cfg.GangWithoutSurvivor)
		if len(gang) < 2 {
			continue
		}
		have := make([]*protocol.CardView, len(gang))
		for i, gi := range gang {
			have[i] = free[gi]
		}
		lost := 0.0
		for _, b := range st.losses(a, have) {
			lost += p.tradedBlockerLoss(st, b, st.w.CombatValue(b))
		}
		killed := p.wideLoss(st, unpumped[ai])
		if lost <= 0 || killed < commanderGangTradeRatio*lost {
			// A free gang is wideGangFirst's; an even trade is left
			// for after the one-to-one blocks.
			continue
		}
		for _, gi := range gang {
			used2[at[gi]] = true
		}
		blocked2[ai] = true
		gv += lost - killed
	}
	if !slices.Contains(blocked2, true) {
		return bv, blocked
	}
	bv2 := gv + oneToOne(used2, blocked2)
	bv2 += p.wideGangs(st, def, swing, unpumped, blockers, used2, blocked2, false)
	if p.wideDefenderGain(st, def, swing, blocked2, bv2) > p.wideDefenderGain(st, def, swing, blocked, bv) {
		return bv2, blocked2
	}
	return bv, blocked
}

// safeLoneBlock reports whether one of blockers can block a alone and
// survive it.
func (p *Policy) safeLoneBlock(st *state, def *SeatEval, a *protocol.CardView, blockers []*protocol.CardView) bool {
	for _, b := range blockers {
		if !couldBlock(st, def.ID, a, b) {
			continue
		}
		if _, attackerKills := st.soloExchange(a, b, p.cfg.AttackStrikeOrder); !attackerKills {
			return true
		}
	}
	return false
}
