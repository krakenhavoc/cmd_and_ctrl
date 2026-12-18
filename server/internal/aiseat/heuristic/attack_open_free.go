package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_open_free.go: damage at a seat with nothing that can block is
// free, so it is sent even when it is small (#6795,
// Config.AttackOpenFree).
//
// decideAttack sends its best attacker only above PassThreshold. That
// bar guards an attack's risks: a block that kills, a trade the bot
// did not want. An attack at a seat with no untapped creature that can
// block it has none of those. What it does cost is already in its
// price: the attacker is tapped through the opponents' turns
// (keepValue, #6608), and the damage is scaled by the seat's threat.
// So a 1/1 at an open seat on turn 3 priced +0.08, or Danitha at a
// seat with no creatures +0.02, was passed, and the judge sent the
// creature each time: 8 of the heuristic's 19 misses in 111 judged
// attack windows of #3615's round 11.
//
// So when no attack clears the bar, the best one at a seat that
// cannot block its attacker is still sent if its whole price,
// keepValue included, is above zero. An attacker with a {T} ability
// (a mana creature, a pinger) is left out: tapping it to attack spends
// that ability, which the attack price does not see.

// freeAttack reports whether the move is an attack that is free in
// this sense: its attacker can't be blocked at its seat, it has no
// {T} ability, and the seat can lose life.
func (p *Policy) freeAttack(st *state, m legal.Move) bool {
	if !p.cfg.AttackOpenFree || !plainAttack(m) {
		return false
	}
	ap := decode[attackParams](m.Params)
	atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
	if atk == nil || def == nil || def.Life <= 0 || def.CantLoseLife || def.NoDamage {
		return false
	}
	if combatPower(atk) <= 0 || hasTapAbility(atk) {
		return false
	}
	return !canBeBlockedAt(st, ap.Target, atk)
}

// hasTapAbility reports whether c has a mana or other activated
// ability with {T} in its cost.
func hasTapAbility(c *protocol.CardView) bool {
	for i := range c.ManaAbilities {
		if c.ManaAbilities[i].TapCost {
			return true
		}
	}
	for i := range c.ActivatedAbilities {
		if c.ActivatedAbilities[i].TapCost {
			return true
		}
	}
	return false
}
