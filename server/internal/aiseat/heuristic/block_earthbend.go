package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_earthbend.go is Config.BlockEarthbendReturns (#7724): an
// earthbent land that dies in a block comes back.
//
// Earthbend makes a land a 0/0 creature with +1/+1 counters, and when it
// dies or is exiled it returns to the battlefield tapped. That return was
// on the wire only as a delayed trigger's label, so a block charged an
// earthbent land as a card lost: in judged-2b0cd995-1635-s1 the bot at 12
// would not block Teysa Karlov (2/4) with its earthbent Smoldering Marsh
// (2/2), which saves 2 and returns, triggering Bristly Bill and Druid
// Class on the way back. The server now marks the return
// (DelayedTriggerView.Returns), and both landfall rows declare what they
// pay (Bill's TargetCounters, Druid Class's life).
//
// With the switch on, a blocker the bot owns that such a return names is
// charged its body, which is its counters, less what one land entering
// pays through the bot's landfall rows (landfallPayoff), and never its
// worth as a card. A Bristly Bill landfall row's counter on a target
// creature is priced as a counter on its source is.

// returnsWhenDies reports whether c, a card the bot owns, comes back to
// the battlefield when it dies: a delayed trigger on the view says so.
func (st *state) returnsWhenDies(c *protocol.CardView) bool {
	if c == nil || st.view == nil || c.Owner != st.me {
		return false
	}
	for i := range st.view.DelayedTriggers {
		dt := &st.view.DelayedTriggers[i]
		if dt.Returns == protocol.DelayedReturnsTapped && slices.Contains(dt.Cards, c.InstanceID) {
			return true
		}
	}
	return false
}

// returningOf is the cards in cs that come back when they die, under the
// switch; nil off.
func (p *Policy) returningOf(st *state, cs []*protocol.CardView) []*protocol.CardView {
	if !p.cfg.BlockEarthbendReturns {
		return nil
	}
	var out []*protocol.CardView
	for _, c := range cs {
		if st.returnsWhenDies(c) {
			out = append(out, c)
		}
	}
	return out
}

// earthbendBlockerLoss is blockerLoss for c, body value v, under the
// switch: v less one land's landfall, at least zero; ok false when c does
// not come back.
func (p *Policy) earthbendBlockerLoss(st *state, c *protocol.CardView, v float64) (float64, bool) {
	if !p.cfg.BlockEarthbendReturns || !st.returnsWhenDies(c) {
		return 0, false
	}
	return max(v-st.landfallPayoff(p.cfg), 0), true
}
