package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// payable_tax.go is #9114's Config.PayUnlessReadsOpenMana: a pay-unless
// counter ("counter target spell unless its controller pays {N}",
// Purpose.CounterUnlessPays) is not cast at a spell whose controller can
// pay N now.
//
// In judged113's games the bot cast Spell Pierce at a Treasure Cruise
// whose caster had 16 mana open, and at a Chain Lightning whose caster
// had 7. Each caster paid {2}, the spell resolved, and the bot lost its
// card for nothing. pierceNow (counter_saves.go, #6717) reads the
// caster's open mana only one way: it stops the bot keeping such a
// counter while the caster can't pay. A pick at a caster who can pay
// was priced like a hard counter at the same spell, so a threat big
// enough cleared the bar whatever mana its caster had left.
//
// The tax is read against openManaOf (every untapped land and mana
// source, a creature only once it can tap) plus the controller's
// floating mana. A spell whose controller has less is priced as before.
// The read is generic mana. A cost that only some mana can pay, or a
// Treasure the caster would rather keep, is not modelled: the caster is
// assumed to pay.
//
// #9119's Config.PayUnlessModeReadsOpenMana reads a mode's tax too. In
// judged113's seed 11130200 the bot cast Mystic Confluence as "counter
// unless its controller pays {3}" and two draws at a Cramped Vents whose
// caster had three open (+6.45). The caster paid, and the bot then cast
// Fierce Guardianship at the same spell. The mode now declares its {3}
// (a mode's Purpose.CounterUnlessPays), and a pick of it is priced at
// nothing while its spell's controller can pay. Each occurrence of the
// mode is paid for on its own, so the taxes aimed at one player's spells
// add up: Mystic Confluence's counter mode chosen three times at a spell
// asks for {9}, and a caster with three open can't save it.

// manaToPay is the mana seat can pay a generic tax with now: its open
// sources and its floating mana.
func (st *state) manaToPay(seat string) int {
	n := st.openManaOf(seat)
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == seat {
			n += protocol.ManaPoolTotal(s.ManaPool)
		}
	}
	return n
}

// payableTaxDeclined reports a cast of a pay-unless counter whose every
// pick is an opponent's spell whose controller can pay the tax now.
func (p *Policy) payableTaxDeclined(st *state, card *protocol.CardView, cp castParams, targets []targetRef) bool {
	if modalCast(card, cp) {
		return p.payableModesDeclined(st, card, cp, targets)
	}
	if !p.cfg.PayUnlessReadsOpenMana || card == nil || card.Purpose == nil || len(targets) == 0 {
		return false
	}
	tax := card.Purpose.CounterUnlessPays
	if tax <= 0 {
		return false
	}
	for _, t := range targets {
		sc := st.stack[t.ID]
		if t.Kind != "card" || sc == nil || sc.Controller == st.me || st.mate(sc.Controller) {
			return false
		}
		if st.manaToPay(sc.Controller) < tax {
			return false
		}
	}
	return true
}

// modalCast reports a cast that names modes, whose picks are read by
// their mode's purpose (castEntryFor).
func modalCast(card *protocol.CardView, cp castParams) bool {
	return card != nil && card.Modes != nil && len(cp.Modes) > 0
}

// modeTax is the tax the mode of pick t declares: the {N} its spell's
// controller pays to keep it (#9119). Zero for a pick of any other mode.
func modeTax(card *protocol.CardView, cp castParams, t targetRef) int {
	if !modalCast(card, cp) || t.Mode < 0 || t.Mode >= len(cp.Modes) {
		return 0
	}
	opt := cp.Modes[t.Mode]
	if opt < 0 || opt >= len(card.Modes.Options) {
		return 0
	}
	if pv := card.Modes.Options[opt].Purpose; pv != nil {
		return pv.CounterUnlessPays
	}
	return 0
}

// paidModePicks is the set of the cast's pay-unless mode picks whose
// spell's controller can pay every such tax the cast aims at their
// spells. A pick at the bot's or a teammate's spell, or at anything but
// a spell, is not in it.
func (p *Policy) paidModePicks(st *state, card *protocol.CardView, cp castParams, targets []targetRef) map[int]bool {
	if !p.cfg.PayUnlessModeReadsOpenMana || !modalCast(card, cp) {
		return nil
	}
	owed := map[string]int{}
	var picks []int
	for i, t := range targets {
		tax := modeTax(card, cp, t)
		if tax <= 0 || t.Kind != "card" {
			continue
		}
		sc := st.stack[t.ID]
		if sc == nil || sc.Controller == st.me || st.mate(sc.Controller) {
			continue
		}
		owed[sc.Controller] += tax
		picks = append(picks, i)
	}
	var paid map[int]bool
	for _, i := range picks {
		if c := st.stack[targets[i].ID].Controller; st.manaToPay(c) >= owed[c] {
			if paid == nil {
				paid = map[int]bool{}
			}
			paid[i] = true
		}
	}
	return paid
}

// untaxedPicks is targets less the pay-unless mode picks whose caster can
// pay (paidModePicks): those counter nothing, so they are priced at
// nothing. targets itself when there are none.
func (p *Policy) untaxedPicks(st *state, card *protocol.CardView, cp castParams, targets []targetRef) []targetRef {
	paid := p.paidModePicks(st, card, cp, targets)
	if len(paid) == 0 {
		return targets
	}
	out := make([]targetRef, 0, len(targets)-len(paid))
	for i, t := range targets {
		if !paid[i] {
			out = append(out, t)
		}
	}
	return out
}

// payableModesDeclined reports a modal cast whose every chosen mode is a
// pay-unless counter and whose every pick is one its caster can pay for:
// what is left of its price is the card's own floor.
func (p *Policy) payableModesDeclined(st *state, card *protocol.CardView, cp castParams, targets []targetRef) bool {
	if len(targets) == 0 {
		return false
	}
	for _, opt := range cp.Modes {
		if opt < 0 || opt >= len(card.Modes.Options) {
			return false
		}
		if pv := card.Modes.Options[opt].Purpose; pv == nil || pv.CounterUnlessPays <= 0 {
			return false
		}
	}
	return len(p.paidModePicks(st, card, cp, targets)) == len(targets)
}
