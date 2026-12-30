package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// become_copy_payment.go is Config.CopyPaymentReadsTargets (#7532,
// #3615 judged48): Aurora Shifter's "At the beginning of combat on your turn,
// you may pay {E}{E}. When you do, this creature becomes a copy of
// another target creature you control". The payment is asked before the
// reflexive trigger's target, and the bot paid whatever it could copy.
// judged48 saw it pay with Satya, Aetherflux Genius, the bot's legendary
// commander, as the only other creature (seeds 7585104 and 7585105):
// the Shifter became a second Satya and the legend rule (CR 704.5j) put
// one of the two into the graveyard. In 7585105 the Shifter was already a
// copy of Aetherstorm Roc, so the payment traded a 3/3 flyer and two
// energy for nothing.
//
// #7422 fixed the pick (copy_pick.go prices a legendary pick at nothing),
// but with one candidate the pick is forced. With the switch, a may-pay
// of the bot's own whose question reads "to copy another creature you
// control" is declined when no other creature the bot controls would make
// a better body than the source is now: each candidate is priced as
// copy_pick.go prices it (copyBody, a legendary one or one that copies as
// a 0/0 at nothing) against the source's own permanentValue. Off, as the
// arena's `heuristic-copypaysblind`, the payment is made as before.

// becomeCopyPaymentText reports whether a may-pay question buys its
// source a copy of another creature the payer controls: Aurora Shifter's
// "pay {E}{E} to copy another creature you control?".
func becomeCopyPaymentText(reason string) bool {
	return strings.Contains(strings.ToLower(reason), " to copy another creature you control")
}

// idleBecomeCopyPayment reports a may-pay of the bot's own that makes its
// source a copy of another creature the bot controls, when no candidate
// copy is worth more than the source as it stands.
func (p *Policy) idleBecomeCopyPayment(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.CopyPaymentReadsTargets || ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me || ch.AnyPlayerOffer != nil {
		return false
	}
	if !becomeCopyPaymentText(ch.Reason) {
		return false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return false
	}
	now := st.w.permanentValue(src)
	for _, c := range st.bfCards() {
		id := c.InstanceID
		if id == ch.Source || c == nil || c.Controller != st.me || !isCreature(c) {
			continue
		}
		// The legend rule keeps one of the two (CR 704.5j).
		if isLegendaryLine(c.TypeLine) {
			continue
		}
		body := copyBody(c)
		// #7286: a creature whose toughness is all counters copies as a
		// 0/0 and dies (CR 704.5f).
		if body.Toughness <= 0 {
			continue
		}
		if st.w.permanentValue(&body) > now {
			return false
		}
	}
	return true
}
