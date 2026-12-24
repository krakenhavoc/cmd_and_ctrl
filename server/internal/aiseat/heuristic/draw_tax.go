package heuristic

import (
	"fmt"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_tax.go is Config.PriceDrawTax (#7574, #3615 data56): a "you may
// draw" whose yes also makes the chooser's spells cost more this turn.
//
// Academy Loremaster asks every player at the beginning of their draw
// step "draw an additional card? (Your spells cost {2} more this
// turn.)". The prompt declares its draw (AcceptDraws) and nothing about
// the increase, so may_draw.go found nothing to charge and the flat yes
// won: 65 of 65 prompts in data56's 42 games, seats holding seven or
// eight cards on two or three lands among them, which then cast nothing
// (seed 7710401, turns 3 and 4).
//
// The increase is declared on the source's triggered row (YesSpellTax,
// wire `yes_spell_tax`). The bot fills the mana it can make now, plus a land drop from its hand,
// with the casts in its hand, worth most first, as tax_before_main.go
// does for Smothering Tithe: once at their printed costs and once with
// {N} more on each. What the casts lose is weighed against the cards the
// yes draws (Weights.Hand each), less any the cleanup step would
// discard. When the casts lose more, it declines; otherwise the prompt
// is answered as before.

// yesSpellTax is the spell tax a triggered row of the prompt's source
// declares its yes takes on (PurposeView.YesSpellTax), zero for none.
func (st *state) yesSpellTax(source string) int {
	src := st.bf[source]
	if src == nil {
		return 0
	}
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.YesSpellTax > 0 {
			return r.Purpose.YesSpellTax
		}
	}
	return 0
}

// drawTaxAnswer scores one answer to a taxed "you may draw" prompt. ok
// is false when the prompt is not one, or the draw is worth its tax.
func (p *Policy) drawTaxAnswer(st *state, ch *protocol.PendingChoiceView, yes bool) (float64, string, bool) {
	if !p.cfg.PriceDrawTax || ch == nil || ch.AcceptDraws <= 0 || ch.Chooser != st.me || st.seat == nil {
		return 0, "", false
	}
	tax := st.yesSpellTax(ch.Source)
	if tax <= 0 {
		return 0, "", false
	}
	units := st.manaAvailable(p.manaModel(st))
	if u, ok := st.landDropUnit(); ok {
		units = append(units, u)
	}
	without, _ := st.castableHandFill(p.cfg, units, 0)
	with, casts := st.castableHandFill(p.cfg, units, tax)
	lost := without - with
	kept := ch.AcceptDraws
	if maxHand := st.seat.MaxHandSize; maxHand >= 0 {
		if over := len(st.seatHand()) + ch.AcceptDraws - casts - maxHand; over > 0 {
			kept = max(0, kept-over)
		}
	}
	gain := float64(kept) * st.w.Hand
	if lost <= gain {
		return 0, "", false
	}
	why := fmt.Sprintf("draw tax: this turn's casts lose %.2f to {%d} more each, over %d card(s) kept (+%.2f)", lost, tax, kept, gain)
	if yes {
		return 0.25, why, true
	}
	return 1, why, true
}

// castableHandFill is castableHandValue with `extra` generic mana added
// to every cast, and the number of casts it makes.
func (st *state) castableHandFill(cfg Config, units []manaUnit, extra int) (float64, int) {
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
		cost := parseManaCost(c.ManaCost, 0)
		cost.generic += extra
		cs = append(cs, cand{st.cardValue(cfg, &c), cost})
	}
	st.myMana = saved
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].v > cs[j].v })
	left := append([]manaUnit(nil), units...)
	var v float64
	n := 0
	for _, c := range cs {
		if rest, ok := payMana(append([]manaUnit(nil), left...), c.cost, nil); ok {
			left = rest
			v += c.v
			n++
		}
	}
	return v, n
}
