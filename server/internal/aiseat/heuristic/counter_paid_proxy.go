package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_paid_proxy.go is Config.CounterProxyByManaPaid (#8613): a
// counterspell cast for an alternative cost keeps the mana-value proxy
// of the mana it pays, not of its printed cost.
//
// An instant without a priced purpose is worth SpellPerMana for each
// point of its mana value (resolvedValueFor's proxy), and valueOfCast
// adds what its targets are worth on top. For a counterspell the target
// is the whole effect, so the proxy only ranks one counter over another
// by printed cost. In bot206's seed 206101 (turn 19, azorius-counters)
// a Lightning Strike was aimed at the bot's Welcoming Vampire. The bot
// pitched An Offer You Can't Refuse to Force of Negation (+3.70) over
// casting the Offer alone for {U} (+3.30), because Force's {1}{U}{U}
// earned 1.20 more proxy than the Offer's {U}. It paid no mana for that
// proxy, and spent two counters on one spell.
//
// With the switch on, a counterspell cast for an alternative cost keeps
// the proxy for that cost's mana value only (a pitch or a free cast keeps
// none) when the window also offers another card's cast for its mana
// cost at the same spell. That is the choice the proxy got wrong. A
// pitch that is the only way to counter is priced as before: the
// proxy is part of what every counter has been tuned to be worth, and
// judged-b1ff2c1d-1510-s3's Force of Negation, pitching Counterspell at
// a Damnation of the bot's board with only Sol Ring up, is still cast.
// A cast for the printed cost is unchanged. Off (the baseline and
// `heuristic-without:CounterProxyByManaPaid`) every cast keeps the
// printed cost's proxy.

// counterUnpaidProxy is the share of counterspell card's mana-value
// proxy that the alternative cost cp claims does not pay, when another
// card's cast for its mana cost at the same spell is on offer; 0 for any
// other cast.
func (p *Policy) counterUnpaidProxy(st *state, card *protocol.CardView, cp castParams, ps purposeSet) float64 {
	if !p.cfg.CounterProxyByManaPaid || card == nil || cp.AlternativeCost == "" || p.purposePriced(ps) {
		return 0
	}
	if card.TargetMode != "stack_spell" || !isType(card, "instant") {
		return 0
	}
	if !st.paidCounterOnOffer(card.InstanceID, spellTargets(card, cp)) {
		return 0
	}
	for i := range card.AlternativeCosts {
		ac := &card.AlternativeCosts[i]
		if ac.Key != cp.AlternativeCost {
			continue
		}
		unpaid := manaValue(card.ManaCost, cp.XValue) - manaValue(ac.ManaCost, cp.XValue)
		if unpaid <= 0 {
			return 0
		}
		return p.cfg.SpellPerMana * float64(unpaid)
	}
	return 0
}

// paidCounterOnOffer reports whether the window offers a cast of a hand
// card other than `except`, for its mana cost, aimed at one of the
// spells in targets.
func (st *state) paidCounterOnOffer(except string, targets []targetRef) bool {
	want := map[string]bool{}
	for _, t := range targets {
		if t.Kind == "card" && st.stack[t.ID] != nil {
			want[t.ID] = true
		}
	}
	if len(want) == 0 {
		return false
	}
	for _, m := range st.landChoices {
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		if cp.InstanceID == "" || cp.InstanceID == except || cp.AlternativeCost != "" || (cp.FromZone != "" && cp.FromZone != "hand") {
			continue
		}
		c := st.mine[cp.InstanceID]
		if c == nil || c.ManaCost == "" {
			continue
		}
		for _, t := range spellTargets(c, cp) {
			if t.Kind == "card" && want[t.ID] {
				return true
			}
		}
	}
	return false
}
