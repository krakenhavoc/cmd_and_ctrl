package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_walker_bounce.go is Config.WalkerBounceOff (#7611): a vigilant
// attack at an opponent's planeswalker that bounces off its controller's
// blockers.
//
// #6795's bounce-off price (attack_bounce_off.go) reaches only attacks at
// players: walkerAttackValue prices the defender's best block at the
// whole loyalty it keeps, so an attack that every block stops is worth
// exactly nothing, and the bounce-off went at a player instead. In
// judged-41b97135-1738-s3 the vigilant 1/5 Ms. Bumbleflower attacked a
// player on 37 for 1 ("bounces off, vigilant, nothing to lose", +0.10)
// beside that player's Garruk, Cursed Huntsman on 2 loyalty: the same
// blockers stop it either way, and unblocked it takes half of Garruk.
//
// With the switch on, such an attack is priced as the player's would be
// (bounceOffVigilance, under the same checks: no blocker kills the
// attacker, alone or with the others; no attack cost; no punisher; no
// forced sacrifice), plus bounceOffVigilance times the share of the
// planeswalker's loyalty it takes if no one blocks. So between two
// bounce-offs it prefers the walker, and it is still too little to outbid
// any attack that deals damage. It is sent the way a player bounce-off
// is: as the attack with nothing to lose, when no other clears
// PassThreshold.

// walkerBounceOff is the price of attack m by atk at planeswalker w when
// it is a vigilant bounce-off with no downside, and whether it is one.
func (p *Policy) walkerBounceOff(st *state, m legal.Move, atk, w *protocol.CardView) (float64, bool) {
	if !p.cfg.WalkerBounceOff || !p.cfg.AttackBounceOff || atk == nil || w == nil || !hasKeyword(atk, "vigilance") {
		return 0, false
	}
	def := st.evals[w.Controller]
	if def == nil || def.Eliminated || protectedFrom(w, atk) {
		return 0, false
	}
	power, left := combatPower(atk), w.Counters["loyalty"]
	if power <= 0 || left <= 0 {
		return 0, false
	}
	_, declared, _ := p.walkerBlockers(st, atk, w)
	if !p.bounceOff(st, atk, def, declared) || !p.bounceOffSafe(st, m, atk) {
		return 0, false
	}
	share := min(1, float64(power)/float64(left))
	return bounceOffVigilance * (1 + share), true
}
