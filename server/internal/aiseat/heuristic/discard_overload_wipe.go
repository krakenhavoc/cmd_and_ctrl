package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_overload_wipe.go is Config.DiscardKeepsOverloadWipe (#10343): a
// discard keeps a card whose overload is a one-sided sweep above the
// single-target instant answers in hand.
//
// The discard prices a nonland card by its printed mana value
// (card_choices.go's spellKeepValue), so Cyclonic Rift is a two-mana
// instant and, in a hand of answers, the cheapest card. Its overload adds
// nothing: the overload is a cost of the card, not its mana value. #8438
// (keep_overload.go) already says why that is wrong for a cast: nothing
// else in hand does what the overload does. #9818 (sweep_hold.go) holds
// the overload for the end step before the bot's turn. The discard did
// not know either. In look46's seed 46460100 (round 4, seq 531)
// esper-control drew to eight in its own end step, holding Anguished
// Unmaking, Farewell, Stroke of Midnight, Cyclonic Rift, Absorb, Murder,
// Negate and Sun Titan. The Rift was priced 2.50 and every other card
// 3.50 or more, so the cleanup would discard it, and #6969
// (cleanup_release.go) let the held Rift go instead: it went at a 2/3
// Brimstone Vandal in round 1, and spent the mana held beside Negate.
//
// With the switch on, a hand card with an alternative cost that declares
// a sweep of the opponents' permanents only, which some opposing
// permanent on the battlefield falls to, is kept overloadWipeEdge above
// the best keep price among the other instant answers in hand
// (instantAnswer: an instant that removes a permanent). A symmetric
// overload (Damn) is left to the wipe pricing it already has
// (deadWipeShare), and so is an overload with nothing to take. Cards that
// are not instant answers keep their order against it: the change is
// only which answer a discard gives up, never an answer for a land.

// overloadWipeEdge is how far above the best single answer such a card
// is kept.
const overloadWipeEdge = 0.25

// overloadWipeKeep is the keep price v of hand card c, raised for a live
// one-sided overload sweep over the hand's single answers.
func (st *state) overloadWipeKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.DiscardKeepsOverloadWipe || c == nil || st.seat == nil || isLand(c) || !st.liveOverloadWipe(c) {
		return v
	}
	top := v
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if h.InstanceID == c.InstanceID || isLand(h) || !instantAnswer(h) || len(oneSidedOverloads(h)) > 0 {
			continue
		}
		top = max(top, st.discardKeepPrice(cfg, h.InstanceID)+overloadWipeEdge)
	}
	return top
}

// liveOverloadWipe reports whether hand card c has a one-sided overload
// sweep that takes an opposing permanent on the battlefield now.
func (st *state) liveOverloadWipe(c *protocol.CardView) bool {
	sweeps := oneSidedOverloads(c)
	if len(sweeps) == 0 {
		return false
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me || st.mates[b.Controller] {
			continue
		}
		for _, s := range sweeps {
			if st.sweepRemoves(b, s, st.me, 0) > 0 {
				return true
			}
		}
	}
	return false
}

// oneSidedOverloads is card c's alternative-cost sweeps that spare the
// caster's own permanents (Cyclonic Rift, Vandalblast, Mizzium Mortars).
func oneSidedOverloads(c *protocol.CardView) []*protocol.SweepView {
	var out []*protocol.SweepView
	for i := range c.AlternativeCosts {
		ac := &c.AlternativeCosts[i]
		if ac.Purpose != nil && ac.Purpose.Sweep != nil && ac.Purpose.Sweep.OpponentsOnly {
			out = append(out, ac.Purpose.Sweep)
		}
	}
	return out
}
