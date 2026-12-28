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
// assumed to pay. A mode's tax (Mystic Confluence's counter mode)
// declares no purpose, so it is not read here.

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
func (p *Policy) payableTaxDeclined(st *state, card *protocol.CardView, targets []targetRef) bool {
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
