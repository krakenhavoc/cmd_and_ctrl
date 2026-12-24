package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// size_growth.go: two things a block costs the bot that blockerLoss and
// blockLossValue read only from the blocker's body as it is now.
//
// Config.BlockPricesSizeGrowth (#7730, judged-7f2eb85e-772-s3): Old
// Stickfingers is a 1/1 with one creature card in its controller's
// graveyard, so a double block on Satya (3/5) spent it before a
// face-down 2/2 that can never turn up. A creature whose size is a
// count (Purpose.SizeCounts) grows as the game goes on, so the bot
// loses more than today's body. The rule: it is charged as the body it
// grows to over sizeGrowthTurns turns, one more of what it counts each
// turn (a land drop for Lumra, an artifact for Master of Etherium, a
// creature card dying or milled for Old Stickfingers). A hand is spent as
// often as it grows, so a size that counts one ("hand") is left as it is.
//
// Config.BlockChargesWither (#7726, judged-6d3a0a0e-2449-s3): a blocker
// that survives costs nothing in blockLossValue, though a wither or
// infect attacker's damage stays on it as -1/-1 counters (CR 702.80a,
// 702.90b), so Valgavoth (8/6) blocked Village Pillagers (5/5 wither)
// and was a 3/1 for good. A surviving blocker of such an attacker is
// charged the share of what losing it would cost (blockerLoss) that the
// counters take of its toughness: Valgavoth left at 1 toughness of 6 is
// five sixths gone, to the next ping or -1/-1 effect. The damage the
// attacker has left after killing what blockLosses says it kills goes,
// all of it, on the survivor it costs most (CR 510.1c lets it divide
// damage as it likes), short of killing it.

// sizeGrowthTurns is how many turns of growth a size-counting creature
// is charged for when a block loses it.
const sizeGrowthTurns = 2

// grownBody is c with sizeGrowthTurns more of what its size counts, or
// c itself when its size counts nothing or the switch is off.
func (p *Policy) grownBody(c *protocol.CardView) *protocol.CardView {
	if !p.cfg.BlockPricesSizeGrowth || c == nil || c.Purpose == nil || c.Purpose.SizeCounts == "" || c.Purpose.SizeCounts == "hand" || !isCreature(c) {
		return c
	}
	body := *c
	body.Power += sizeGrowthTurns
	body.Toughness += sizeGrowthTurns
	return &body
}

// leavesCounters reports whether atk's combat damage to a creature is
// dealt as -1/-1 counters: wither (CR 702.80a) or infect (CR 702.90b).
func leavesCounters(atk *protocol.CardView) bool {
	return hasKeyword(atk, "wither") || hasKeyword(atk, "infect")
}

// witherCost is what the -1/-1 counters atk's damage leaves on the
// blockers that survive it cost the bot: the damage left after killing
// lost goes on the survivor it shrinks most, short of lethal. Zero when
// the switch is off or atk deals its damage the usual way.
func (p *Policy) witherCost(st *state, atk *protocol.CardView, blockers, lost, kept []*protocol.CardView) float64 {
	if !p.cfg.BlockChargesWither || !leavesCounters(atk) {
		return 0
	}
	left := assignable(atk, blockers)
	for _, b := range lost {
		if k := lethalFrom(atk, b); k > 0 {
			left -= k
		}
	}
	if left <= 0 {
		return 0
	}
	worst := 0.0
	for _, b := range blockers {
		if containsCard(lost, b) || containsCard(kept, b) || protectedFrom(b, atk) {
			continue
		}
		t := effectiveToughness(b)
		d := min(left, t-1)
		if d <= 0 {
			continue
		}
		worst = max(worst, p.blockerLoss(st, b)*float64(d)/float64(t))
	}
	return worst
}
