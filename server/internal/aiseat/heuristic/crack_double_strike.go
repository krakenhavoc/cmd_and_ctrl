package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// crack_double_strike.go is Config.CrackBackDoubleStrike: an opposing
// double striker's next hit at the bot counts twice.
//
// A creature with double strike deals both first-strike and regular
// combat damage (CR 702.4b), so an unblocked one deals its power twice,
// and both hits go on its commander-damage track when it is a commander
// (CR 903.10a). The reads of what the opponents hit the bot for next
// took its power once: the crack-back's tally of what gets through
// (crackTally) and the weight it matches the bot's home blockers by
// (crackBackSwings), cmdrKills (#7055's lethal commander, which the
// crack-back, the race, the Fog and the shield reads share), and the
// removal side's commanderLethalNext and commanderClock. So Aurelia, the
// Law Above wearing Embercleave (6/6, double strike) at 9 commander
// damage read as 15 of 21, a hit short of lethal, and the bot tapped its
// only flying blocker to attack.
//
// With the switch on those reads take combatDamage, the power twice
// over for a double striker. The bot's own attacks and blocks, which
// read double strike already (race.go, gang.go, block_double_strike.go),
// are untouched. Off (the baseline and
// `heuristic-without:CrackBackDoubleStrike`) the hit is its power.

// threatHit is what opposing creature a deals the bot with one unblocked
// hit: its power, twice over for a double striker with the switch on.
func (st *state) threatHit(a *protocol.CardView) int {
	if st.crackDouble {
		return combatDamage(a)
	}
	return combatPower(a)
}
