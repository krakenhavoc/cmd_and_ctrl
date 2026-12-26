package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// push_value.go — #6726: an attacker in an all-in push is priced by
// what it adds to the kill (Config.PushByKill).
//
// When lethalPush says the whole swing kills a seat, each attacker at
// that seat got LethalBonus on top of its ordinary attackValue. That
// price still charges what a block saves the defender, the attacker's
// power at MarginalLife(def.Life), and near zero life that is more
// than the bonus. In B seed 7120, round 11, the bot had eleven 6/6s
// and the seat was on 2 with two blockers: each attack priced −52 +
// 50, and the bot passed. In E seed 7429, round 13, under a {4}{2}{2}{2}
// attack tax, the bot could pay for two attackers and chose a 1/1 and a
// 3/3 over a 49/47 trampler: the bigger the attacker, the more its
// blocked damage was worth to a seat on 7.
//
// With the knob on, an attack at a seat in the push is worth
// LethalBonus plus the damage it adds past the seat's best blocks to
// the attackers already declared there (lethalCombat with and without
// it, as marginAttack measures), less the attack tax. The seat dies
// either way, so what its blocks would save it is not a cost.

// pushAttackValue is atk's price at seat in a push, before the tax.
func (p *Policy) pushAttackValue(st *state, atk *protocol.CardView, seat string) float64 {
	committed := committedAttackers(st, st.evals[seat])
	blockers := defenderBlockers(st, seat)
	base := lethalCombat(st, seat, committed, blockers)
	gain := lethalCombat(st, seat, append(committed[:len(committed):len(committed)], atk), blockers) - base
	if p.cfg.PushLeastPower {
		// push_least.go: damage past the kill is worth nothing here.
		if need, ok := pushNeed(st, seat, base); ok && gain > need {
			return p.cfg.LethalBonus + float64(need)*p.cfg.DamageToOpponent - p.overkillCharge(gain-need)
		} else if ok {
			// push_fodder.go: power the seat's blockers soak up.
			return p.cfg.LethalBonus + float64(max(gain, 0))*p.cfg.DamageToOpponent - p.idlePowerCharge(atk, gain)
		}
	}
	return p.cfg.LethalBonus + float64(max(gain, 0))*p.cfg.DamageToOpponent
}

// overkillCharge is PushLeastPower's charge for `over` points of damage
// past the kill. With Config.PushOverkillCapped (#3615 judged38) it is
// at most half of LethalBonus: the charge only ranks the attackers that
// make the kill, smallest first, and must not price the one that does
// below passing. In judged38's seed 1380101 a 1535/1535 trample menace
// Mossborn Hydra was the only attacker that got past four blockers to a
// seat on 26; charged 1509 × 0.05 it priced at −42, and it stayed home
// while three non-trample attackers were blocked.
func (p *Policy) overkillCharge(over int) float64 {
	c := float64(over) * p.cfg.PushOverkill
	if p.cfg.PushOverkillCapped {
		c = min(c, p.cfg.LethalBonus/2)
	}
	return c
}
