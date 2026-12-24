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

// reserveCrackBackMargin is how much bigger than the board shows the
// worst crack-back may turn out for reserveYields: half again, the room
// for a pump, a haste creature or an attack trigger the view hides.
const reserveCrackBackMargin = 1.5

// reserveYields is Config.ReserveYieldsToCrackBack (#7284, #3615
// judged28): the reserve lets the bot's last body attack while the bot
// would live through every opponent swinging everything it has at the bot
// before the bot untaps, with nothing at home and half again the damage.
//
// The reserve answers one question, whether the bot dies for having
// tapped its last blocker, and answers it by a life total. The board
// answers it better. In `judged-d2b2ab61-871-s1` Shredder, Shadow Master
// stayed home at 17 life with 9 power on the three boards together, so
// no crack-back came near killing the bot. In `judged-61af93ae-1230-s3`
// Kynaios and Tiro face 10 power at 8 life, and stay.
//
// Yielding is not attacking: the attack still pays its keepValue (#6608)
// and has to beat passing, so the switch needs AttackKeepsBlockers.
func (p *Policy) reserveYields(st *state) bool {
	if !p.cfg.ReserveYieldsToCrackBack || !p.cfg.AttackKeepsBlockers || st.myEval == nil {
		return false
	}
	share, _ := p.crackBackThreat(st, nil)
	return share*float64(len(st.opps))*reserveCrackBackMargin < float64(st.myEval.Life)
}
