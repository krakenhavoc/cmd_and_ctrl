package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cmdr_track_reserve.go is Config.OpenedTrackMeetsReserve (#10360, #3615 judged159):
// the commander hit a removal opens (cmdr_track_opened.go, #7715) is no
// hit when the attack reserve keeps that commander home.
//
// Below ReserveLife, with an opposing creature on the table, decideAttack
// keeps AttackReserve bodies home (combat.go, attack_reserve.go), and its
// last body does not attack unless the crack-back is survivable
// (reserveYields). commanderTrackOpened credited the hit of every
// commander able to attack, so in judged159's seed 15960001 (table F6,
// round 9) the bot on 10 life, with Satya, Aetherflux Genius its only
// creature, let Path to Exile go at a summoning-sick Trostani, Selesnya's
// Voice (+1.16, the only creature able to block Satya at a seat on 24) for
// +7.86 of opened commander track. That outweighed the card's held best
// pick, the tapped Wurmcoil Engine (+6.69, opened_pick.go). Then the
// reserve kept Satya home, the bot attacked nobody, Trostani went back to
// the command zone, and the bot died to the next seat's attack that round
// with Wurmcoil still in play.
//
// With the switch on, a commander the reserve would keep home, by the same
// test decideAttack makes before it prices an attacker, opens nothing on
// the track. A hit that ends the track, a vigilance commander, an attack
// whose copy deals damage as it enters, or one a free attack trigger
// untaps still counts, as decideAttack lets those attack.

// reserveKeepsCommander reports whether decideAttack's reserve keeps the
// bot's creature c home this turn.
func (p *Policy) reserveKeepsCommander(st *state, c *protocol.CardView, toGo int) bool {
	if !p.cfg.OpenedTrackMeetsReserve || st.myEval == nil || combatPower(c) >= toGo {
		return false
	}
	if st.myEval.Life >= p.reserveLife(st) || p.opposingCreatures(st) == 0 {
		return false
	}
	keepHome := p.cfg.AttackReserve
	if keepHome > 0 && p.reserveGuardsNothing(st) {
		keepHome = 0
	}
	if keepHome > 0 {
		keepHome = max(keepHome-len(st.mateHome()), 0)
	}
	if keepHome == 0 || p.reserveBodies(st, 0) > keepHome || p.reserveYields(st) {
		return false
	}
	return !hasKeyword(c, "vigilance") && p.copyEntryValue(st, c) <= 0 && !p.untapsAsItAttacks(st, c)
}
