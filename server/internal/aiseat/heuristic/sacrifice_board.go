package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_board.go is #7615's Config.SacrificePicksReadBoard (#3615): an
// edict's pick ("each player sacrifices a creature", a choose_cards prompt
// with the sacrifice destination) reads the permanents on the battlefield.
//
// The prompt lists its candidates as bare cards: body, types and counters,
// with no ability rows, anthems, keyword grants or mana abilities. The
// pick priced those, so an engine cost its body alone and #7401's and
// #7498's charges, which read the anthems and grants, were always zero on
// a real edict:
//
//   - The Eldest Reborn took Stridehangar Automaton, a 1/4 at -3.3, over
//     the Thopter token it pumps at -4.4 (judged-cda17709-1743-s2).
//   - Kaya's Guile took Ainok Bond-Kin, which gives Treebeard first
//     strike, over a 2/2 (judged-539f16f6-1304-s3).
//   - Plaguecrafter took Omnath, Locus of Rage, with a land in hand to
//     make a 5/5, over the commander, Lord Windgrace, at 3 loyalty
//     (judged-62636acc-830-s2). Omnath's rows and its landfall payoff
//     were not in the price.
//
// With the switch on the pick prices the battlefield's own copy of each
// card, and charges its landfall payoffs and declared yield too, as a
// sacrifice_choice has since #7401. Off, and for a card that is not on the
// battlefield, the prompt's copy is priced as before.

// edictPickLoss is what the permanents ids cost the bot when an edict's
// pick sacrifices them, before the death payoffs it keeps are credited.
func (p *Policy) edictPickLoss(st *state, ids []string, lookup func(string) *protocol.CardView) float64 {
	board := p.cfg.SacrificePicksReadBoard
	read := func(id string) *protocol.CardView {
		if c := st.bf[id]; board && c != nil {
			return withLastingRows(c)
		}
		return lookup(id)
	}
	var v float64
	for _, id := range ids {
		c := read(id)
		if c == nil {
			continue
		}
		v += st.sacrificeLoss(p.cfg, c) + p.landGiveUpColors(st, c)
		if board && p.cfg.SacrificeKeepsEngines && c.Controller == st.me {
			// #7401's other two terms; the anthems are edictGrantLoss's.
			v += p.landfallLoss(st, c) + p.engineYieldValue(st, c)
		}
	}
	// #7498: and what it gives the creatures that stay
	// (sacrifice_grant.go).
	return v + p.edictGrantLoss(st, ids, read)
}

// withLastingRows is c without the rows that may have nothing left to do:
// one marked spent (rowSpent), "enters with …", and a triggered row that
// declares nothing, which on a view without the mark, or on a card whose
// trigger is written out by hand, may be spent too. Counted, Genesis Hydra as a
// 1/1 cost more than Llanowar Elves (judged-bdeb1f2f-556-s0).
func withLastingRows(c *protocol.CardView) *protocol.CardView {
	out := *c
	out.AbilityRows = nil
	for i := range c.AbilityRows {
		r := c.AbilityRows[i]
		spent := rowSpent(&r) || strings.HasPrefix(strings.ToLower(r.Label), "enters with ") ||
			r.Kind == "triggered" && r.Purpose == nil && !r.Dies
		if !spent {
			out.AbilityRows = append(out.AbilityRows, r)
		}
	}
	return &out
}
