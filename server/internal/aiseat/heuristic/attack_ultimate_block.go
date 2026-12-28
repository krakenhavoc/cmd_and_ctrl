package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_ultimate_block.go is Config.UltimateDelayNeedsDamage: the
// premium urgentWalkerAttack adds for an ultimate an attack puts back
// (#6897) needs the damage to reach the planeswalker.
//
// A creature that blocks the attacker takes its combat damage, and the
// planeswalker loses no loyalty: a blocked creature assigns its combat
// damage to the creatures blocking it (CR 510.1c). The walker price
// (walkerAttackValue) already reads the defender's best block, but the
// premium was the walker's whole worth again whatever blocked. So in
// the bot286 Oathbreaker audit a Beast went at Elspeth, Knight-Errant on
// 6, 7, 8 and 9 loyalty four turns running and was chumped each time by
// the Soldier her +1 makes, and Merciless Executioner (3/1) went at
// Garruk Wildspeaker on 4 and traded with the 5/3 Beast that blocked
// it. Each was priced near +7 for an ultimate the block kept where it
// was.
//
// redirectToUltimate is left as it is: it moves an attack a race or
// attrition plan has already sent at the walker's controller, where the
// same creatures can block it, so a block costs that attack nothing more
// at the walker (#6897's Evolution Sage at Lord Windgrace,
// judged-b21546e3-2424-s2).
//
// The defender keeps the ultimate when it has a creature free to block
// the attacker (walkerBlockers: one the bot's other attackers at that
// seat don't already draw; two for menace), a block gains it something
// as the walker price reads blocks (walkerBestBlock: the loyalty kept and
// the attacker killed, less the blocker lost and the cards a clamp on the
// attacker draws as it dies), and the attack is not a
// certain kill past every blocker (a trampler, certainWalkerKill). A
// trampler's excess still counts, under Config.TramplersKillWalkers: the
// premium stays when what tramples over every blocker in front of it at
// once still puts the ultimate back.

// blockKeepsUltimate reports whether w's controller can block atk and
// keep w's ultimate where it is. left is w's loyalty less the power the
// bot has already sent at it.
func (p *Policy) blockKeepsUltimate(st *state, atk, w *protocol.CardView, left int) bool {
	if !p.cfg.UltimateDelayNeedsDamage {
		return false
	}
	blockers, _, free := p.walkerBlockers(st, atk, w)
	if free == 0 || hasKeyword(atk, "menace") && free < 2 {
		return false
	}
	up, ok := p.certainWalkerKill(st, atk, w, blockers)
	if ok {
		return false
	}
	// A block that costs the defender more than the loyalty it keeps
	// (walkerAttackValue's "blockers can't profit") is not made, and a
	// kill is charged the cards the bot's clamps draw from it (#7725,
	// killDrawsCharge): #6897's Evolution Sage under Skullclamp.
	if p.walkerBestBlock(st, atk, blockers, p.walkerLoyaltyValue(st, w, combatPower(atk), left), p.killDrawsCharge(st, atk)) <= 0 {
		return false
	}
	// #9180: a trampler's excess over every blocker in front of it at
	// once, read as certainWalkerKill reads it.
	if !p.cfg.TramplersKillWalkers || !hasKeyword(up, "trample") {
		return true
	}
	through := combatPower(up)
	for _, b := range blockers {
		through -= toughAbsorb(up, b)
	}
	return ultimateDelay(w, left, max(through, 0)) <= 0
}
