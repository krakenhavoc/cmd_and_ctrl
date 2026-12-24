package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_power_payoff.go — #7804 (bot57): a sacrifice_choice asked by a
// trigger whose row declares what the sacrifice buys.
//
// Altar of the Wretched asks "you may sacrifice a nontoken creature" as a
// yes/no, then asks which creature as a plain sacrifice_choice, and draws
// (then mills) as many cards as that creature's power. The pick was
// priced as "sacrifice the least" alone, so the cheapest creature went,
// whatever its power: in seed 795700204 an empty-handed bot gave up its
// 0-power Francisco and drew nothing, beside 2-power creatures.
//
// With Config.SacrificePickReadsPayoff each answer adds the payoff the
// source's triggered row declares (Purpose.SacrificePayoff), read for the
// creature named, as sacrificePayoffGain prices the "you may sacrifice X"
// prompt. A payoff that is the same for every pick changes no order.

// sacrificeChoicePayoff is the declared payoff of giving up the one
// permanent named to a sacrifice_choice from the bot's own triggered row,
// 0 when there is none.
func (p *Policy) sacrificeChoicePayoff(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if !p.cfg.SacrificePickReadsPayoff || ch == nil || len(named) != 1 {
		return 0
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return 0
	}
	var sp *protocol.SacrificePayoffView
	for _, r := range src.AbilityRows {
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.SacrificePayoff != nil {
			sp = r.Purpose.SacrificePayoff
			break
		}
	}
	if sp == nil {
		return 0
	}
	gone := st.bf[named[0]]
	if gone == nil || gone.Controller != st.me {
		return 0
	}
	return p.sacrificePayoffGain(st, sp, src, gone)
}

// powerDrawsValue is what drawing `gone`'s power in cards is worth, with
// as many milled after when mills is set: the cards kept under the
// library clock (libraryDraws), and a large loss when the draw, or the
// mill that follows it, empties the library.
func (p *Policy) powerDrawsValue(st *state, gone *protocol.CardView, mills bool) float64 {
	n := gone.Power
	if n <= 0 {
		return 0
	}
	spent := n
	if mills {
		spent += n
	}
	if _, decks := p.libraryDraws(st, float64(spent)); decks {
		return -st.w.Hand * float64(spent)
	}
	kept, _ := p.libraryDraws(st, float64(n))
	return st.w.Hand * kept
}
