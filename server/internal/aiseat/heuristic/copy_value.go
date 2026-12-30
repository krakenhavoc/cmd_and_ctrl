package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_value.go — #6758 and #6667: a pick a row copies (TargetPurpose.
// Copies: Stella Lee's "Copy target instant or sorcery spell you
// control", Twincast, Strionic Resonator's "Copy target triggered ability
// you control") is priced by what the copy does.
//
// Nothing on the wire said the row copied its pick, so the bot's own
// spell on the stack was priced as countered (cardTargetValue:
// -2 × CounterValue) and Stella Lee's copy was never used (0 of 26
// seat-games on the otc-quick-draw table, priced about -6.4 each time).
// An ability on the stack had no price at all, so Strionic Resonator's
// copy kept the flat ActivateBase less its mana and was never used
// either (0 of 18 seat-games).
//
// With Config.PriceCopies a copied pick is worth:
//
//   - a spell: what the spell is worth once it resolves (resolvedValueFor,
//     the price a cast of it reads), at the X and modes it was cast with,
//     never below zero. The copy is the row's controller's, so the same
//     price whoever controls the original (Twincast may copy any spell).
//     The original's picks are not priced again: "you may choose new
//     targets for the copy" is a choice made at resolution;
//   - an ability: what its source row's declared purpose does
//     (purposeValue), the row found by the stack item's label. A row that
//     declares no purpose (Pantlaza's "discover X") keeps the old price:
//     nothing says what a copy of it would do.

// copyPickValue prices one pick whose entry declares a copy. False when
// the entry declares none, or the pick is an ability whose row declares
// nothing the bot prices.
func (p *Policy) copyPickValue(st *state, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceCopies || e == nil || !e.Copies || t.Kind == "player" {
		return 0, false
	}
	if c := st.stack[t.ID]; c != nil {
		var ps purposeSet
		x := 0
		it := st.spellItemOf(c)
		if it != nil {
			x = it.XValue
			for _, pv := range stackItemPurposes(c, it) {
				ps.add(pv)
			}
		} else if c.Purpose.Priced() {
			ps.addCard(c.Purpose)
		}
		// #9182 (doomed_twice.go): a copied sweep takes what the original
		// leaves.
		return max(0, p.copiedSweepValue(st, it, func() float64 {
			return p.resolvedValueFor(st, c, x, ps, false, false)
		})), true
	}
	it := st.stackItem(t.ID)
	if it == nil || it.Kind == "spell" {
		return 0, false
	}
	pv := st.stackAbilityPurpose(it)
	var ps purposeSet
	ps.add(pv)
	team, teamOK := p.copiedTeamCountersValue(st, it, pv)
	if !p.purposePriced(ps) {
		if teamOK {
			return team, true
		}
		return 0, false
	}
	return max(0, p.copiedSweepValue(st, it, func() float64 {
		return p.purposeValue(st, ps, it.XValue, nil, false)
	})+team), true
}

// copiedTeamCountersValue is #6809's Config.PriceCopiedTeamCounters: a
// copy of a triggered row that puts +1/+1 counters on each creature of
// TeamSubtype its controller controls (Hakbal of the Surging Soul's
// combat explore, declared `team_counters` 1 on each Merfolk) is worth
// those counters, one per such creature of the bot's times its counter
// doublers, at the weights teamCountersPutValue prices Leyline of
// Abundance's at. A copy that reaches no creature is worth nothing.
// False when the switch is off, the item is not the bot's, or its row
// declares no team counters: such a row's purpose prices nothing here,
// so the copy kept the flat ActivateBase and Strionic Resonator never
// copied Hakbal (judged-5316555a-1023-s1).
func (p *Policy) copiedTeamCountersValue(st *state, it *protocol.StackItemView, pv *protocol.PurposeView) (float64, bool) {
	if !p.cfg.PriceCopiedTeamCounters || it == nil || pv == nil || pv.TeamCounters <= 0 || it.Controller != st.me {
		return 0, false
	}
	sub := strings.ToLower(pv.TeamSubtype)
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller == st.me && isCreature(b) && !b.CantHaveCounters && (sub == "" || hasSubtypeWord(b, sub)) {
			n++
		}
	}
	return float64(n*pv.TeamCounters*st.counterMultiplier()) * (st.w.Power + st.w.Toughness), true
}

// stackItem is the stack item with id, nil if there is none.
func (st *state) stackItem(id string) *protocol.StackItemView {
	for i := range st.view.StackItems {
		if it := &st.view.StackItems[i]; it.ID == id {
			return it
		}
	}
	return nil
}

// stackAbilityPurpose is the declared purpose of the row an ability on the
// stack came from, nil when the row or its purpose is not found: an
// activated row by its label (stackItemRow), a triggered row by its label
// with the source's name dropped from the front, as the wire's
// `ability_rows` spell it ("Pantlaza, Sun-Favored — discover X" is the
// row "Discover X").
func (st *state) stackAbilityPurpose(it *protocol.StackItemView) *protocol.PurposeView {
	if _, row := st.stackItemRow(it); row != nil {
		return row.Purpose
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil {
		src = st.mine[it.SourceCardID]
	}
	if src == nil {
		return nil
	}
	label := strings.TrimPrefix(it.Label, src.Name+" — ")
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "triggered" && (r.Label == it.Label || strings.EqualFold(r.Label, label)) {
			return r.Purpose
		}
	}
	return nil
}

// copyUseOrLose reports whether m copies a spell or an ability on the
// stack that copyPickValue prices, which gets LeftoverThreshold rather than the instant-speed bar:
// the copy can be made only while its pick is on the stack, and the
// window closes when it resolves, as a turn's loyalty activation is lost
// at cleanup (loyalty_eot.go).
func (p *Policy) copyUseOrLose(st *state, m legal.Move) bool {
	if !p.cfg.PriceCopies {
		return false
	}
	var picks []targetRef
	var entry func(targetRef) *protocol.TargetPurposeView
	switch m.Kind {
	case legal.KindActivate:
		cp := decode[activateParams](m.Params)
		src := st.bf[cp.SourceCardID]
		if src == nil {
			return false
		}
		picks = cp.Targets
		entry = func(t targetRef) *protocol.TargetPurposeView { return rowEntryFor(src, cp.AbilityIndex, t) }
	case legal.KindCast:
		cp := decode[castParams](m.Params)
		card := st.castSource(cp.InstanceID)
		if card == nil {
			return false
		}
		picks = cp.Targets
		entry = func(t targetRef) *protocol.TargetPurposeView { return castEntryFor(card, cp, t) }
	default:
		return false
	}
	for _, t := range picks {
		// Only a copy priced by what it does: one of a row that declares
		// nothing keeps the old bar.
		if _, ok := p.copyPickValue(st, t, entry(t)); ok {
			return true
		}
	}
	return false
}
