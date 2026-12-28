package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cmdr_crack.go — #7055 (Config.CrackBackCommanderDamage): the
// crack-back counts commander damage, not only life and poison.
//
// The attack side's crack-back checks (crackBackThreat for keepValue,
// raceAfter for the two-turn race and the attrition exchanges) weighed
// the opponents' power against the bot's life. A seat at 18 commander
// damage from Aurelia, the Law Above (5/5 flier) sent Valgavoth, its
// only flying blocker, into an attrition swing ("crack-back 5 < my 16")
// and died to the next hit at 25 life (data19 56307 A, turn 26). The
// kill side already reads the commander-damage track
// (attack_next_kill.go), and the block side since #6796.
//
// An opposing commander whose next hit, at its power, takes the bot's
// commander damage from it to the lethal setting is a lethal attacker:
// the crack-back is lethal unless the blockers at home can stop every
// such commander at once (matchBlocks, the crack-back's own edges).

// cmdrLethal is the commander-damage total that loses the game.
func (st *state) cmdrLethal() int {
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		return s.CommanderDamage
	}
	return 21
}

// cmdrKills reports whether a, an opposing commander, kills the bot by
// commander damage with one unblocked hit.
func (st *state) cmdrKills(a *protocol.CardView) bool {
	if a == nil || !a.IsCommander || st.seat == nil || a.Controller == st.me {
		return false
	}
	p := st.cmdrHit(a, 0)
	return p > 0 && st.seat.CommanderDamage[a.InstanceID]+p >= st.cmdrLethal()
}

// cmdrCrackLethal reports whether some opposing commander in attackers
// connects with home as the bot's blockers and kills it by commander
// damage. The home blockers are matched to those commanders first: the
// bot spends them there before anywhere else.
func (st *state) cmdrCrackLethal(attackers, home []*protocol.CardView) bool {
	var lethal []*protocol.CardView
	for _, a := range attackers {
		if st.cmdrKills(a) {
			lethal = append(lethal, a)
		}
	}
	if len(lethal) == 0 {
		return false
	}
	return crackBackPower(st, lethal, home) > 0
}
