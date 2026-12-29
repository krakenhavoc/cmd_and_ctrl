package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_walker_exposed.go is Config.WalkerOutnumberLoss (#10004): an
// attack at a planeswalker is not "undefended" while a blocker kills
// the attacker for free.
//
// walkerAttackValue called an attack at a walker undefended once the bot
// had declared as many attackers at that seat as it had blockers, on the
// reading that the earlier attackers draw every block. The defender
// picks its blocks (CR 509.1a), and a blocker that kills the new
// attacker without dying takes it instead. In bot313's audit (32 games)
// three small attackers joined a bigger one at a walker, were blocked by
// the defender's only untapped creature and died for nothing: seed
// 31310403 round 5, Deeproot Elite (1/1) at Vraska, Betrayal's Sting on
// 2 beside Thrashing Brontodon, blocked by Professional Face-Breaker
// (2/3); seed 31310400 round 6, Topography Tracker (2/2) at Karn past
// Hazel of the Rootbloom (3/5); seed 31310602 round 7, Thelonite Hermit
// (1/1) at Ugin past a face-down 2/2.
//
// An attack at a player has had this guard since #4316
// (Config.PriceOutnumberLoss in attackValueOf). With the switch on, the
// walker price does the same: when such a blocker exists, the attack is
// priced against the defender's best block, as it is with a blocker to
// spare.

// walkerFreeKill reports whether one of blockers kills atk and lives.
func (p *Policy) walkerFreeKill(st *state, atk *protocol.CardView, blockers []*protocol.CardView) bool {
	if !p.cfg.WalkerOutnumberLoss {
		return false
	}
	for _, b := range blockers {
		if bk, ak := st.soloExchange(atk, b, p.cfg.AttackStrikeOrder); bk && !ak {
			return true
		}
	}
	return false
}
