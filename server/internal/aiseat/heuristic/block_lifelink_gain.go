package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_lifelink_gain.go — #9600 (Config.BlockLifelinkGain): the life a
// block by one of the bot's lifelink creatures gains it.
//
// A lifelink creature's controller gains as much life as the damage it
// deals (CR 702.15b), and a blocker deals its combat damage to the
// attacker it blocks (CR 510.1c), whether that attacker lives or dies.
// lifelink_blocks.go (#6727) counts that gain in the kill checks, but
// decideBlock priced a block only by the damage it stops, its kill and
// its losses. So a lifelinker and another creature that both kill an
// attacker and live tied, and the bot took whichever move was listed
// first. In bot269's games, Felix Five-Boots blocked a 1/1 Human beside an
// idle Wurmcoil Engine at 15 life (seed 12690901, turn 8). Savage Ventmaw
// blocked Inspiring Overseer over Betor, Ancestor's Voice at 3 life
// (seed 12690306, turn 14).
//
// The gain is priced like the damage a block saves: at the life curve's
// desperate price while the bot's life is at stake, and at its marginal
// price otherwise. A lifelinker the block loses counts only while the
// bot's life is at stake. At a comfortable total a trade is priced by
// what the bodies are worth. A lifelinker gains nothing when the damage it would
// deal never lands. That happens when it dies to a first-striking
// attacker before regular damage, when the attacker dies in the
// first-strike step before the lifelinker strikes, or when the attacker
// is protected from it. A held Fog prevents the damage too, and the
// caller skips that case.

// blockLifelinkGain is the life the lifelink creatures in adding gain by
// blocking atk in gang (adding is a subset of gang). Unless dying is
// true, a lifelinker the block loses gains nothing here. A trade or a
// chump is priced by its body: Wurmcoil Engine's 6 life does not pay for
// trading it with a 1/1 deathtouch Rat at a comfortable total
// (block_own_death_test.go). Zero with the knob off.
func (p *Policy) blockLifelinkGain(st *state, atk *protocol.CardView, gang, adding []*protocol.CardView, dying bool) int {
	if !p.cfg.BlockLifelinkGain {
		return 0
	}
	gain := 0
	lost := p.blockLosses(st, atk, gang)
	for _, b := range adding {
		if !hasKeyword(b, "lifelink") || combatPower(b) <= 0 {
			continue
		}
		if protectedFrom(atk, b) || grantedProtection(atk, b) {
			continue
		}
		if containsCard(lost, b) && !dying {
			continue
		}
		if !firstStrikes(b) {
			// CR 510.4: the attacker strikes first. A lifelinker its damage
			// kills then deals no regular damage.
			if firstStrikes(atk) && containsCard(lost, b) {
				continue
			}
			// An attacker the gang's first strikers destroy is gone before
			// the regular damage step, so this blocker deals it nothing.
			if diesFirst(atk, gang) {
				continue
			}
		}
		dealt := combatPower(b)
		// A double striker hits again in the regular step, unless the
		// first-strike damage already destroyed the attacker.
		if hasKeyword(b, "double strike") && !diesFirst(atk, gang) {
			dealt *= 2
		}
		gain += limitedDamage(atk, dealt)
	}
	return gain
}

// lifelinkGainPrice prices gain points of life gained in this combat.
// through is the damage still getting through once this block is made
// (#10038). While the bot is desperate it pays the desperate price, the
// same as damage saved. That holds only when the gain lands no later
// than the damage that would kill it: a lifelinker without first strike
// gains in the regular step, after a first-striking attacker's damage.
// So with a first striker coming at the bot, such a lifelinker's gain
// gets the marginal price.
//
// With the life curve on (Config.BlockLifeCurve) the desperate price is
// the curve's worth of the gain on top of the life the combat leaves:
// Weights.LifeCostValue of losing gain points from life-through+gain. It
// takes no flat DesperateDamage floor, which is for damage that decides
// whether the bot lives. A gain that is what keeps it alive (life-through
// at or below 0) is still dear on the curve. Before #10038 the gain was
// priced against the damage before the block, so a chump that already
// stopped the hit was paid again for its lifelink life, as the points
// just above death. Olivia, Opulent Outlaw, the bot's commander, then
// chumped a 5/4 trampler at 26 life over a spare Rogue token (bot316,
// seed 31610300 game 27b5299c turn 10). At 5 life a lifelink commander
// chumped a lone 5/5 that a 1/1 Spirit token could chump as well.
func (p *Policy) lifelinkGainPrice(st *state, incoming map[string]*protocol.CardView, adding []*protocol.CardView, life, through, gain int, desperate bool) float64 {
	if desperate && (allFirstStrike(adding) || !anyFirstStriker(incoming)) {
		if p.cfg.BlockLifeCurve {
			return st.w.LifeCostValue(life-through+gain, gain)
		}
		return p.desperateSaved(st, life, through, gain)
	}
	return float64(gain) * st.w.MarginalLife(life)
}

// allFirstStrike reports whether every lifelink creature in cards deals
// first-strike damage.
func allFirstStrike(cards []*protocol.CardView) bool {
	for _, c := range cards {
		if hasKeyword(c, "lifelink") && !firstStrikes(c) {
			return false
		}
	}
	return true
}

// anyFirstStriker reports whether an attacker in incoming deals
// first-strike damage.
func anyFirstStriker(incoming map[string]*protocol.CardView) bool {
	for _, c := range incoming {
		if firstStrikes(c) && combatPower(c) > 0 {
			return true
		}
	}
	return false
}
