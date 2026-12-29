package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// x_bound_cast.go is Config.PriceBoundX (#9783): a cast whose targets the
// X bounds ("with mana value X or less": Finale of Promise) is offered at
// the X its targets need, and an X past that is priced as wasted.
//
// The enumerator announced each target set at the largest X the mana
// pays, and a spell that declares no purpose is priced at SpellPerMana for
// each point of X, so the X past the target's mana value raised the price
// though it did nothing. In bot283's precon games (seed 283201, otc table,
// turn 8) Finale of Promise was cast for X=7 to recast a 3-mana Cultivate,
// with all ten sources, and Crackling Spellslinger stayed in hand.
//
// With the switch the bot names, through legal.Options.OfferX, each mana
// value of a card one of the cast's X-bound clauses can take, and the
// card's MoreAtX ("if X is 10 or more"). The enumerator offers each target
// set at the smallest named X its targets meet as well (legal/cast.go).
// The X past the largest mana value the cast targets is charged what the
// proxy pays for it, plus boundXWaste, below the card's MoreAtX; from
// MoreAtX up a bigger X does more, and is not charged. A purposed spell is
// priced by its purpose, which does not grow with X, so it is left alone.

// boundXWaste is what each point of an X its targets have no use for costs
// on top of the proxy's price: a tie-break between two X values that do
// the same, as cycleXWaste is.
const boundXWaste = 0.01

// boundClauses is card's target clauses that the announced X bounds by
// mana value.
func boundClauses(card *protocol.CardView) []*protocol.LegalTargetsView {
	if card == nil {
		return nil
	}
	var out []*protocol.LegalTargetsView
	if len(card.Clauses) > 0 {
		for i := range card.Clauses {
			if card.Clauses[i].ManaValueAtMostX {
				out = append(out, &card.Clauses[i])
			}
		}
		return out
	}
	if card.LegalTargets != nil && card.LegalTargets.ManaValueAtMostX {
		out = append(out, card.LegalTargets)
	}
	return out
}

// boundXs is the X values in lo..hi worth announcing for a cast of card
// whose targets the X bounds: each mana value a bound clause can take, and
// the card's MoreAtX.
func (p *Policy) boundXs(card *protocol.CardView, lo, hi int) []int {
	if !p.cfg.PriceBoundX {
		return nil
	}
	clauses := boundClauses(card)
	if len(clauses) == 0 {
		return nil
	}
	var out []int
	add := func(x int) {
		if x >= lo && x <= hi && !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	for _, cl := range clauses {
		for _, mv := range cl.ManaValues {
			add(mv)
		}
	}
	if card.Purpose != nil && card.Purpose.MoreAtX > 0 {
		add(card.Purpose.MoreAtX)
	}
	slices.Sort(out)
	return out
}

// boundXWaste is what cast cp of card is charged for the X its targets
// have no use for: the X past the largest mana value it targets in a bound
// clause, below the card's MoreAtX. Nothing when a target's mana value is
// unknown, or the cast targets nothing.
func (p *Policy) boundXWaste(card *protocol.CardView, cp castParams) float64 {
	if !p.cfg.PriceBoundX || cp.XValue <= 0 || len(cp.Targets) == 0 {
		return 0
	}
	if card.Purpose != nil && card.Purpose.MoreAtX > 0 && cp.XValue >= card.Purpose.MoreAtX {
		return 0
	}
	clauses := boundClauses(card)
	if len(clauses) == 0 {
		return 0
	}
	used := 0
	for _, t := range cp.Targets {
		if t.Kind != "card" {
			continue
		}
		mv, known := -1, false
		for _, cl := range clauses {
			if v, ok := cl.ManaValues[t.ID]; ok {
				mv, known = v, true
				break
			}
		}
		if !known {
			return 0
		}
		used = max(used, mv)
	}
	if cp.XValue <= used {
		return 0
	}
	return (p.cfg.SpellPerMana + boundXWaste) * float64(cp.XValue-used)
}
