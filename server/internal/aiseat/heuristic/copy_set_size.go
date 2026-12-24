package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_set_size.go is Config.CopyPickReadsSetSize (#7621): a token copy
// with the total size of the creatures on offer is priced at that size, not
// at the size of the one it copies.
//
// Benthic Anomaly's token has the total power and toughness of every
// creature chosen, whichever of them it copies. The pick was priced by the
// original's body, so the biggest one won and what the copy keeps (its
// keywords and abilities) hardly counted: a 14/15 copy of Rampaging Baloths
// over one of Aurelia, the Law Above, who flies and has haste
// (judged-f2fb51b7-1440-s0).
//
// The totals are named by the printed text of the ability on the stack that
// asks. A copy with a size of its own (Echoing Assault's 1/1) keeps the
// original's: nothing on the wire declares it.

// askingAbilityText is the printed text, lower case, of the ability on the
// stack whose resolution asks ch; "" when the view does not show one.
func (st *state) askingAbilityText(ch *protocol.PendingChoiceView) string {
	if ch == nil || ch.Source == "" {
		return ""
	}
	for i := len(st.view.StackItems) - 1; i >= 0; i-- {
		if it := &st.view.StackItems[i]; it.SourceCardID == ch.Source && it.Kind != "spell" {
			return strings.ToLower(it.AbilityText)
		}
	}
	return ""
}

// totalCopySize is the size of a copy that has the total power and
// toughness of the creatures ch offers. False when the ability that asks
// does not say so, or one of them is not on the battlefield.
func (st *state) totalCopySize(ch *protocol.PendingChoiceView) (power, toughness int, ok bool) {
	text := st.askingAbilityText(ch)
	if !strings.Contains(text, "power is equal to the total power of those creatures") ||
		!strings.Contains(text, "toughness is equal to the total toughness of those creatures") ||
		len(ch.Options) == 0 {
		return 0, 0, false
	}
	for i := range ch.Options {
		c := st.bf[ch.Options[i].InstanceID]
		if c == nil {
			return 0, 0, false
		}
		power += c.Power
		toughness += c.Toughness
	}
	return power, toughness, true
}
