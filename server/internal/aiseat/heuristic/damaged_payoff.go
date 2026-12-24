package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// damaged_payoff.go is Config.DamageFeedsPayoffs (#7099): damage that
// does not kill an opposing creature, dealt to one that pays its
// controller whenever it is dealt damage.
//
// Damage that kills nothing is worth DamageChip of the creature, which is
// nothing: marked damage wears off in the cleanup step (CR 514.2). At a
// creature like Boros Reckoner ("whenever this creature is dealt damage,
// it deals that much damage to any target") it is worth less than that,
// because its controller is paid for it. In judged-3b5d134f-1664-s1
// (#3615 judged22) Kaervek's 1 damage went to the Reckoner, a 3/3.
//
// The catalog marks the row (`damaged_payoff` on ability_rows), and every
// price of declared damage at a creature reads it through
// damageCardValue: a trigger's or a spell's printed amount, a bite's
// (the biter's power, bites.go) and a fight's (fightValue). Damage that
// kills the creature keeps its removal price.

// damagedPayoffCost is what one firing of an opposing payoff costs the
// bot: Config.DeathPayoff's default, the price of one firing of a death
// payoff.
const damagedPayoffCost = 0.6

// feedsDamagedPayoff reports whether dmg damage from source at opposing
// creature c sets off a payoff of its controller's. Damage protection
// prevents, or of 0, is not dealt (CR 702.16e, CR 120.8).
func (p *Policy) feedsDamagedPayoff(c, source *protocol.CardView, dmg int) bool {
	if !p.cfg.DamageFeedsPayoffs || dmg <= 0 || protectedFrom(c, source) {
		return false
	}
	for i := range c.AbilityRows {
		if c.AbilityRows[i].DamagedPayoff {
			return true
		}
	}
	return false
}
