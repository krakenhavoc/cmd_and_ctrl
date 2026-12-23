package heuristic

import (
	"fmt"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tax_before_main.go weighs an opponent's mana tax asked in the bot's
// own upkeep or draw step (#3615): Smothering Tithe's "pay {2}?" on the
// bot's draw for the turn.
//
// tax.go weighs a tax against the turn plan, but the plan is chosen in
// the main phase, after the draw step, so a tax asked before it was
// always paid: in the baseline logs the bot paid every Tithe it could,
// eleven in one game, each out of the mana its main phase was about to
// spend.
//
// Here the bot asks what the mana buys this turn. It fills the mana it
// can make now, plus a land drop from its hand, with the casts in its
// hand, worth most first (cardValue, read as castable), once with the
// tax paid and once without. When paying costs it more than the decline
// gives its owner (giftsValue, as tax.go prices it), it declines.
// Otherwise, including a tax whose source declares nothing, it pays as
// before. With Config.TaxReadsMainPhase the mana and the casts are read as
// the main phase will have them (tax_main_phase.go).

// taxBeforeMain answers an opponent's mana tax in the bot's own upkeep
// or draw step. ok is false when it has nothing to say.
func (p *Policy) taxBeforeMain(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.PriceTaxBeforeMain || ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me ||
		ch.PayCost == "" || ch.PayCards != nil || len(ch.PayEither) > 0 || ch.PayEnergy != nil || ch.PayLife != nil ||
		ch.PayDamage != nil || ch.PayNothing || ch.TapCost != nil || ch.PhyrexianSymbols > 0 || ch.AnyPlayerOffer != nil {
		return false, "", false
	}
	if !st.myTurn || !beforeMainStep(st.step) {
		return false, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller == st.me || src.Controller == "" || st.targetedByMe(src.InstanceID) {
		return false, "", false
	}
	gift, found := declineGift(src)
	if !found {
		return false, "", false
	}
	units := st.manaAvailable(p.manaModel(st))
	if u, ok := st.landDropUnit(); ok {
		units = append(units, u)
	}
	tax := parseManaCost(ch.PayCost, 0)
	rest, paid := payMana(append([]manaUnit(nil), units...), tax, nil)
	if !paid {
		return false, "", false
	}
	without := st.castableHandValue(p.cfg, units)
	with := st.castableHandValue(p.cfg, rest)
	if p.cfg.TaxReadsMainPhase {
		if without, with, paid = p.mainPhaseCasts(st, tax); !paid {
			return false, "", false
		}
	}
	cost := -p.giftsValue(st, map[string]*giftAmounts{src.Controller: &gift}, nil)
	what := "a card"
	if gift.draws == 0 {
		what = "a token"
	}
	if lost := without - with; lost > cost {
		return true, fmt.Sprintf("tax: keep the mana for this turn's casts (+%.2f) over %s for its owner (−%.2f)", lost, what, cost), true
	}
	return false, fmt.Sprintf("tax: pay it; this turn's casts lose %.2f, %s for its owner costs %.2f", without-with, what, cost), true
}

// beforeMainStep reports whether a step comes before the first main
// phase of its turn.
func beforeMainStep(step string) bool {
	switch step {
	case "untap", "upkeep", "draw":
		return true
	}
	return false
}

// landDropUnit is the mana a land in the bot's hand adds if it is played
// this turn: one unit of the colours it makes. False with no land in
// hand or no land drop left.
func (st *state) landDropUnit() (manaUnit, bool) {
	if st.seat == nil || st.seat.LandsPlayedThisTurn >= max(st.seat.LandDropsPerTurn, 1) {
		return 0, false
	}
	var best manaUnit
	found := false
	for _, c := range st.seatHand() {
		if !isLand(&c) {
			continue
		}
		var u manaUnit
		for k := range producedColors(&c) {
			u |= colorMask(k)
		}
		if u == 0 {
			u = manaC
		}
		if !found || popCount(u) > popCount(best) {
			best, found = u, true
		}
	}
	return best, found
}

func popCount(u manaUnit) int {
	n := 0
	for ; u != 0; u &= u - 1 {
		n++
	}
	return n
}

// castableHandValue is what the casts the bot's hand can make with
// `units` are worth: its nonland cards, worth most first, each cast when
// what is left still pays for it.
func (st *state) castableHandValue(cfg Config, units []manaUnit) float64 {
	type cand struct {
		v    float64
		cost manaCost
	}
	saved := st.myMana
	st.myMana = len(units) + 1 // castable: no "can't cast it for a while" discount
	var cs []cand
	for _, c := range st.seatHand() {
		if isLand(&c) || c.ManaCost == "" {
			continue
		}
		cs = append(cs, cand{st.cardValue(cfg, &c), parseManaCost(c.ManaCost, 0)})
	}
	st.myMana = saved
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].v > cs[j].v })
	left := append([]manaUnit(nil), units...)
	var v float64
	for _, c := range cs {
		if rest, ok := payMana(append([]manaUnit(nil), left...), c.cost, nil); ok {
			left = rest
			v += c.v
		}
	}
	return v
}
