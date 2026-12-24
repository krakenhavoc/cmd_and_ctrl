package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_first_strike_trample.go is Config.BlockFirstStrikeTramples
// (#3615 bot62): what a trampler puts past a first-strike blocker, as the
// DEFENDER counts it.
//
// connects (gang.go) asks overflowPast, which asks trampleAbsorb, and
// trampleAbsorb credits any first-strike blocker facing an attacker
// without first strike with the trampler's whole power. That is the
// attacker's optimistic half (trample.go): it must err toward less
// damage. #6729 (Config.FirstStrikeTeam) fixed the attacker's bound;
// the block scorer still read it, where the same rule errs toward more
// safety than there is. In seed 6262101, turn 22, the bot was on 26
// facing 24, all but 2 of it from tramplers. It read Thalia (2/1, first
// strike) on Rampaging Baloths (7/7) as holding all 7, chumped it, and
// held back 1; Thalia on Courser of Kruphix (2/4) holds back 2.
//
// With the switch on, a blocked trampler without first strike is held in
// full only when its first-strike blockers kill it before it deals
// damage (diesFirst, gang.go, which losses and orderedKills already read:
// their damage reaches its toughness, or one has deathtouch, and it is not
// indestructible). Otherwise each blocker absorbs what the engine assigns
// it (toughAbsorb, CR 702.19b, 510.1c-d).

// blockTrampleConnects is what trampler atk deals the bot past blockers
// when its first-strike blockers can't kill it first; ok is false when
// the switch is off or the rule does not apply, and connects stands.
func (p *Policy) blockTrampleConnects(atk *protocol.CardView, blockers []*protocol.CardView) (int, bool) {
	return firstStrikeTrampleConnects(p.cfg.BlockFirstStrikeTramples, atk, blockers)
}

// firstStrikeTrampleConnects is blockTrampleConnects for callers without
// a Policy (blockSet carries the switch).
func firstStrikeTrampleConnects(on bool, atk *protocol.CardView, blockers []*protocol.CardView) (int, bool) {
	if !on || len(blockers) == 0 || !hasKeyword(atk, "trample") || firstStrikes(atk) {
		return 0, false
	}
	held := false
	for _, b := range blockers {
		if firstStrikes(b) {
			held = true
			break
		}
	}
	if !held || diesFirst(atk, blockers) {
		return 0, false
	}
	left := max(combatPower(atk), 0)
	for _, b := range blockers {
		left -= toughAbsorb(atk, b)
	}
	return max(left, 0), true
}
