package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_attack_doubling.go is Config.OwnAttackDoubling: the bot's own
// "whenever this attacks, double the +1/+1 counters on each creature you
// control" in its swing (look25).
//
// own_attack_pumps.go (#6724) taught lethalCombatWith the bot's own
// attack-trigger team pumps (Goreclaw). Kalonian Hydra's row declares
// `self_attacks` and `doubles_team_counters`, which priced the Hydra's
// cast (#7653, attack_doubling.go) and an opponent's Hydra as a removal
// target (#6921), but not the swing it is in. Seed 2525100 (curated table
// 2, develop 9c5cdc3a5), round 9: mono-green-stompy at 7 life sent all
// thirteen of its creatures at a seat on 31, because without the
// doubling the kill needed every one of them through six blockers. With
// it (the Hydra 8 → 16 trample, seven Plants each two counters bigger)
// the swing dealt 61, and the last opponent's 30 power killed the bot
// the next turn through the blockers it had sent.
//
// With the switch on, while the swing is still to come (attackToCome)
// and one of the bot's attackers carries such a row, each attacker gets
// its +1/+1 counters again per row, net of -1/-1 counters. The bot's
// counter doublers (Doubling Season) are left out, so the count never
// runs ahead of the board. It runs before the team pumps, as the bot orders the
// triggers ("producers before what reads them"), so Goreclaw's power-4
// test reads the doubled power. Only creatures in the swing are read,
// and only the bot's own: a row needs its source to attack.

// ownAttackDoubled is attackers with the bot's own attack-trigger
// counter doubling added, or attackers itself when there is none or the
// swing is already declared. The view is not touched.
func ownAttackDoubled(st *state, attackers []*protocol.CardView) []*protocol.CardView {
	if st == nil || !st.ownAttackDoubling || !st.myTurn || !st.attackToCome() {
		return attackers
	}
	rows := 0
	for _, a := range attackers {
		if a.Controller != st.me {
			return attackers
		}
		rows += attackDoublingRows(a)
	}
	if rows == 0 {
		return attackers
	}
	if rows > 3 {
		rows = 3
	}
	out := make([]*protocol.CardView, len(attackers))
	for i, a := range attackers {
		n := a.Counters["+1/+1"] - a.Counters["-1/-1"]
		if n <= 0 || a.CantHaveCounters {
			out[i] = a
			continue
		}
		cp := *a
		add := n*(1<<rows) - n
		cp.Power += add
		cp.Toughness += add
		out[i] = &cp
	}
	return out
}

// attackDoublingRows counts c's triggered rows that double the team's
// +1/+1 counters as c attacks.
func attackDoublingRows(c *protocol.CardView) int {
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_attacks" && r.Purpose.DoublesTeamCounters {
			n++
		}
	}
	return n
}
