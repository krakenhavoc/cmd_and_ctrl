package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_ping_price.go is #6868's Config.PriceAttackPings: Hellrider's pings
// in the price of a swing that does not kill.
//
// #6955 (attack_pings.go) counts the bot's "creature_attacks" rows in the
// kill check (lethalCombatWith), so a swing the pings make lethal is sent.
// A swing that kills nobody was still priced on its combat damage alone:
// in round 11, A 11007 T7, Hellrider and five Goblins against three seats
// with one blocker each priced the wide swing at −0.19 with six pings not
// counted, and passed. With the switch on, the pings each new attacker sets
// off (attackPings, amplified as the row's source's damage) are added to
// the swing's damage in wideValue and to one attacker's in attackValue, at
// the same rate and threat scale as combat damage. No block stops them.

// pingPrice is what the pings of attackers sent at seat def are worth, as
// combat damage at that seat is priced. Zero with the switch off, for a
// seat that cannot lose life or take damage, and once the attack is
// declared (attackPings).
func (p *Policy) pingPrice(st *state, def *SeatEval, attackers []*protocol.CardView) (float64, int) {
	if !p.cfg.PriceAttackPings || def == nil || def.CantLoseLife || def.NoDamage {
		return 0, 0
	}
	n := attackPings(st, attackers, nil)
	if n <= 0 {
		return 0, 0
	}
	v := float64(n) * p.cfg.DamageToOpponent
	if p.cfg.ThreatWeightedAttacks {
		v *= st.threatDamageScale(def.ID)
	}
	return v, n
}
