package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// first_strike_counters.go — #6724: a first striker's hit that grows
// the rest of the swing.
//
// Drana, Liberator of Malakir has flying and first strike, and
// "whenever Drana deals combat damage to a player, put a +1/+1 counter
// on each attacking creature you control". Her hit lands in the
// first-strike damage step, its trigger resolves there (CR 510.4), and
// every other attacker deals its regular damage a point bigger. Judged
// window judged-dc8e04b7-1840-s2 (#3615 judged18): a seat on 14 with
// two untapped ground blockers and no flier. Drana 4, Olivia 6 and an
// unblocked 5-power creature make 15 only with the counters; without
// them the all-in reads 4 short, so the bot sent Olivia alone at
// another seat as a two-turn race.
//
// The row declares {fires: combat_damage_to_player, attacker_counters:
// 1} (ADR 0241's amendment of 2026-12-22). With
// Config.FirstStrikeHitCounters, lethalCombatWith (every check that
// asks what the bot's swing deals) adds, before the amplifiers read
// power, the declared counters of each first striker in the swing that
// no blocker can block to each attacker that deals regular damage only.
// A first striker without double strike has dealt its damage by then,
// so it gains nothing, and a double striker is left as it is, so the
// count never exceeds what the hit gives. Counter doublers multiply the
// counters, as they do the bot's own counters elsewhere
// (counterMultiplier). It counts only while the swing is still to come,
// as own_attack_pumps.go's pumps do: once the attack is declared the
// view's power shows what has happened.

// firstStrikeHitCountered is attackers with their first strikers' sure
// hits' counters added, or attackers itself when there are none. The
// view is not touched.
func firstStrikeHitCountered(st *state, defender string, attackers, blockers []*protocol.CardView) []*protocol.CardView {
	if st == nil || !st.firstStrikeHitCounters || !st.myTurn || len(attackers) < 2 || !st.attackToCome() {
		return attackers
	}
	n := 0
	for _, a := range attackers {
		if a.Controller != st.me {
			return attackers
		}
		per := attackerCounters(a)
		if per <= 0 || combatPower(a) <= 0 || (!hasKeyword(a, "first strike") && !hasKeyword(a, "double strike")) {
			continue
		}
		if slices.ContainsFunc(blockers, func(b *protocol.CardView) bool { return couldBlock(st, defender, a, b) }) {
			// A blocker can stop the hit, so the counters are not sure.
			continue
		}
		n += per
	}
	if n <= 0 {
		return attackers
	}
	n *= st.counterMultiplier()
	out := make([]*protocol.CardView, len(attackers))
	for i, a := range attackers {
		if hasKeyword(a, "first strike") || hasKeyword(a, "double strike") {
			out[i] = a
			continue
		}
		c := *a
		c.Power += n
		c.Toughness += n
		out[i] = &c
	}
	return out
}

// attackerCounters is the +1/+1 counters c's declared
// combat_damage_to_player rows put on each attacker per hit.
func attackerCounters(c *protocol.CardView) int {
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "combat_damage_to_player" {
			n += r.Purpose.AttackerCounters
		}
	}
	return n
}
