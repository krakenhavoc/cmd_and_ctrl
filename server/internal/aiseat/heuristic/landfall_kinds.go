package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_kinds.go is Config.LandfallPayoffKinds (#7135): three landfall
// rows whose payout no printed amount says.
//
// lands7's audit (#6765) judged the land played before Mossborn Hydra,
// Seer's Sundial and Titania, Nature's Force a clear mistake: their rows
// declared no `landfall_payoff`, so LandfallPayoffFirst never saw them as
// payoffs. Each now declares one, with a field that says what the amounts
// cannot:
//
//   - `doubles_counters` (Mossborn Hydra): one land doubles the +1/+1
//     counters on its source, so it pays as many counters as the source
//     has, and one for a card not yet on the battlefield, which enters
//     with its counter.
//   - `cost` (Seer's Sundial's {2}): the draw is had only when the mana is
//     paid, so the row is priced at its payout less the mana, at
//     landfallManaShare of a token each, and the payoff goes before the
//     land only when the mana left after casting it pays the cost.
//   - `land_subtype` (Titania's Forest): only a land of that subtype pays.
//     Where the land is not known, the row is priced at the share of the
//     bot's lands, on the battlefield and in hand, that have it; before
//     the land drop, the payoff goes first only when the land has it.
//
// With the switch off a row that declares any of the three is read as no
// landfall row at all, as before the declarations.

// landfallRowRead reports whether the policy reads landfall row l: any
// declared row with the switch on, and one without the #7135 fields with
// it off.
func landfallRowRead(cfg Config, l *protocol.LandfallPayoffView) bool {
	if l == nil {
		return false
	}
	if !cfg.LandfallQuestCounters && l.QuestCounters > 0 {
		return false
	}
	if !cfg.LandfallProliferate && l.Proliferate > 0 {
		return false
	}
	return cfg.LandfallPayoffKinds || !landfallRowHasKinds(l)
}

// landfallRowHasKinds reports whether l declares any of #7135's fields.
func landfallRowHasKinds(l *protocol.LandfallPayoffView) bool {
	return l.DoublesCounters || l.Cost > 0 || l.LandSubtype != ""
}

// landfallKindsAdjust is landfallRowValue's price v of row l with its
// cost taken off and its land subtype's share applied.
func (st *state) landfallKindsAdjust(cfg Config, l *protocol.LandfallPayoffView, v float64) float64 {
	if !cfg.LandfallPayoffKinds {
		return v
	}
	if l.Cost > 0 && v > 0 {
		v = max(v-landfallManaShare*cfg.TokenWeight*float64(l.Cost), 0)
	}
	if l.LandSubtype != "" {
		v *= st.landSubtypeShare(l.LandSubtype)
	}
	return v
}

// landfallDoublingValue is what one land pays card c through row l's
// doubling: the counters c has (one for a card that enters with its
// counter), at a +1/+1 counter's price each.
func (st *state) landfallDoublingValue(cfg Config, c *protocol.CardView, l *protocol.LandfallPayoffView) float64 {
	if !cfg.LandfallPayoffKinds || l == nil || !l.DoublesCounters || c == nil || c.CantHaveCounters {
		return 0
	}
	n := max(c.Counters["+1/+1"], 1)
	return (st.w.Power + st.w.Toughness) * float64(n)
}

// landSubtypeShare is the share of the bot's lands, on the battlefield
// and in hand, with land subtype sub. One when it has none.
func (st *state) landSubtypeShare(sub string) float64 {
	sub = strings.ToLower(sub)
	lands, with := 0, 0
	count := func(c *protocol.CardView) {
		if !isLand(c) {
			return
		}
		lands++
		if hasSubtypeWord(c, sub) {
			with++
		}
	}
	if st.view != nil {
		cards := st.view.Battlefield.Cards
		for i := range cards {
			if cards[i].Controller == st.me {
				count(&cards[i])
			}
		}
	}
	if st.seat != nil {
		for i := range st.seat.Hand.Cards {
			count(&st.seat.Hand.Cards[i])
		}
	}
	if lands == 0 {
		return 1
	}
	return float64(with) / float64(lands)
}

// landfallFiresFor reports whether casting payoff c before land pays out
// when the land enters, with `left` mana after the cast: some read row of
// c whose land subtype, if any, the land has, and whose cost, if any,
// `left` pays. Always true with the switch off.
func (st *state) landfallFiresFor(cfg Config, c, land *protocol.CardView, left int) bool {
	if !cfg.LandfallPayoffKinds {
		return true
	}
	for _, r := range c.AbilityRows {
		if landfallCombatRow(cfg, &r) {
			// #8300: Moraug's landfall reads no subtype and costs nothing.
			return true
		}
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.LandfallPayoff == nil {
			continue
		}
		l := r.Purpose.LandfallPayoff
		if l.LandSubtype != "" && (land == nil || !hasSubtypeWord(land, strings.ToLower(l.LandSubtype))) {
			continue
		}
		if l.Cost > left {
			continue
		}
		return true
	}
	return false
}
