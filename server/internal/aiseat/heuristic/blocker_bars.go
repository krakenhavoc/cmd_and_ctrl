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
