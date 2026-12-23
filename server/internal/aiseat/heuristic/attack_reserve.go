package heuristic

// attack_reserve.go is Config.ReserveCountsBlockers (#3615 judged28): the
// attack reserve counts the bot's creatures that can block, not only the
// ones offered an attack.
//
// Below ReserveLife, with an opposing creature on the table, decideAttack
// keeps AttackReserve bodies home: an attacker is skipped while the bodies
// left number no more than the reserve. Those bodies were the creatures
// offered an attack, so a creature that cannot attack this turn but can
// block the crack-back (summoning sick, or with defender) did not count.
// In judged28's `judged-27c82f68-1139-s0` (otc-most-wanted, seed 370505, table T5,
// round 6) the bot was at 13 life with Olivia, Opulent Outlaw untapped
// and Kamber, the Plunderer and Laurine, the Diversion summoning sick. No
// opponent had an untapped flyer, but Olivia was the only creature that
// could attack, so she was the reserve and stayed home: no lifelink, no
// Treasure, no Bandana card. Kamber and Laurine block on the next turn
// either way.
//
// With the switch on, the reserve counts every untapped creature the bot
// controls that can block on the crack-back: homeBlockers (a creature
// goaded to attack is not home), less a suspected one (CR 701.60c: it
// can't block). The creatures offered an attack are among them, so the
// count is never smaller than before. What an attack costs the defence is
// still priced, attacker by attacker, by keepValue (#6608).

// reserveBodies is the count decideAttack's reserve compares with
// keepHome: offered, the creatures offered an attack, or with the switch
// on, the bot's untapped creatures that can block, whichever is more.
func (p *Policy) reserveBodies(st *state, offered int) int {
	if !p.cfg.ReserveCountsBlockers || st.view == nil {
		return offered
	}
	n := 0
	for _, c := range homeBlockers(st) {
		if c.Suspected {
			continue
		}
		n++
	}
	return max(n, offered)
}
