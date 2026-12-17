package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// lifelink_blocks.go — #6727: a seat's lifelink blockers in the kill
// checks (Config.LifelinkBlocks).
//
// unblockedPower and lethalCombat answer "does this swing kill the
// seat?" by comparing the damage that gets past its best blocks with
// its life. A blocker with lifelink gains its controller the combat
// damage it deals (CR 702.15b), and it deals that damage whichever
// attacker it blocks, so the seat's best defence always includes it.
// In 220 logged games the bot called 7 swings in 6 games a kill that a
// lifelink block undid: Wurmcoil Engine under an Overrun "lethal
// line", Teval on a seat at 2 that the trim had marked dead after
// three 2/2s, Atraxa three turns running.
//
// With the knob on, both report the seat's net loss: the damage
// through less what its lifelink creatures that could block one of
// the attackers gain. That only ever makes a kill rarer, the direction
// unblockedPower's estimate is allowed to err.

// lifelinkGain is what defender's lifelink blockers gain by blocking
// this swing: each one that could legally block some attacker with
// power, and is not kept off by that attacker's protection, deals its
// combat damage (double strike twice). Zero with the knob off.
func lifelinkGain(st *state, defender string, attackers, blockers []*protocol.CardView) int {
	if st == nil || !st.lifelinkBlocks {
		return 0
	}
	gain := 0
	for _, b := range blockers {
		if !hasKeyword(b, "lifelink") || combatPower(b) <= 0 {
			continue
		}
		for _, a := range attackers {
			if combatPower(a) > 0 && couldBlock(st, defender, a, b) && !grantedProtection(a, b) && !protectedFrom(a, b) {
				gain += combatDamage(b)
				break
			}
		}
	}
	return gain
}

// netOfLifelink is through less the defender's lifelink gain, never
// below zero.
func netOfLifelink(st *state, defender string, through int, attackers, blockers []*protocol.CardView) int {
	if g := lifelinkGain(st, defender, attackers, blockers); g > 0 {
		return max(through-g, 0)
	}
	return through
}
