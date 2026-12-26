package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// blocker_bars.go is Config.ReadBlockerBars (#7550): "can't be blocked by
// creatures with power 2 or less" and the other comparisons of power, read
// off CardView.CantBeBlockedBy (ADR 0045's amendment of 2026-12-23).
//
// couldBlock never saw the rule, so every untapped creature could block
// such an attacker. In the bot32 audit's window (seed 7600104, round 8,
// seat 0) Questing Beast went at a 6-life seat whose creatures all had
// power 2 or less, priced as chumped by a 1/1 Human. couldBlock now leaves
// the barred creatures out, and every attack price, the wide swing, the
// kill checks and the crack-back read it.
//
// Config.ReadAttackerBars (#8392) is the blocker's side, off
// CardView.CantBlockAttackers (ADR 0045's amendment of 2026-12-26). Sidar
// Kondo of Jamuraa's "creatures your opponents control without flying or
// reach can't block creatures with power 2 or less" was a closure the view
// never carried, so in the bot152 audit (seed 1522000, turn 8, seat 2) the
// Sidar seat kept thirteen 1/1 tokens home, though twelve of them could
// not be blocked at a seat on 13 life. couldBlock now leaves out a blocker
// whose rule refuses the attacker, by the attacker's power in the view it
// is given, so a pump that lifts a token past 2 lets the blockers back in.

// barredFromBlocking reports whether one of atk's declared rules keeps blk
// from blocking it, by the power each has in the views it is given. A kind
// this policy does not know bars nothing.
func barredFromBlocking(atk, blk *protocol.CardView) bool {
	if atk == nil || blk == nil {
		return false
	}
	for _, r := range atk.CantBeBlockedBy {
		power := powerForComparison(blk)
		switch r.Kind {
		case "power_at_most":
			if r.Amount != nil && power <= *r.Amount {
				return true
			}
		case "power_at_least":
			if r.Amount != nil && power >= *r.Amount {
				return true
			}
		case "power_greater_than_own":
			if power > powerForComparison(atk) {
				return true
			}
		case "power_less_than_own":
			if power < powerForComparison(atk) {
				return true
			}
		}
	}
	return false
}

// blockerBarredFrom reports whether one of blk's declared blocker-side
// rules keeps it from blocking atk, by atk's power in the view it is given.
// A kind this policy does not know bars nothing.
func blockerBarredFrom(blk, atk *protocol.CardView) bool {
	if atk == nil || blk == nil {
		return false
	}
	for _, r := range blk.CantBlockAttackers {
		power := powerForComparison(atk)
		switch r.Kind {
		case "power_at_most":
			if power <= r.Amount {
				return true
			}
		case "power_at_least":
			if power >= r.Amount {
				return true
			}
		}
	}
	return false
}
