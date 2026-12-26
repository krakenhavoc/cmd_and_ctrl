package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// pair_table.go — #7962: which creature could block which, asked once a
// board.
//
// The race and attrition searches ask couldBlock of the same few hundred
// pairs for every swing they try on a board, in the crack-back, the
// defender's blocks and next turn's attack, and it was a third of a slow
// decision. A pairTable keeps the answers for the creatures of one view.
//
// couldBlock reads the two cards, the defending seat's lands (landwalk),
// two Config switches and noBlock, so the table names the view, the board
// and the switches it was filled under, and is not read when one of them is
// another, or while noBlock is set. Views are read-only once built. A card
// that is not the view's own (a grown or pumped copy, a card shrunk by
// flanking) is not in the table and is asked afresh. A struct copy of the
// state with the same view shares the table.
type pairTable struct {
	view                    *protocol.GameView
	board                   *protocol.CardView
	cards                   int
	protection, blockerBars bool
	attackerBars            bool

	at map[*protocol.CardView]int // the view's creatures
	// ans is, per defending seat, the answer for each attacker (row) and
	// blocker: 0 not asked, 1 it could, 2 it could not.
	ans map[string][]uint8
}

// makePairTable gives st a pairTable of its view, unless it has one.
func (st *state) makePairTable() {
	if st.view == nil || len(st.view.Battlefield.Cards) == 0 || st.pairs.reads(st) {
		return
	}
	t := &pairTable{
		view: st.view, board: &st.view.Battlefield.Cards[0], cards: len(st.view.Battlefield.Cards),
		protection: st.protectionEvades, blockerBars: st.blockerBars, attackerBars: st.attackerBars,
		at: map[*protocol.CardView]int{}, ans: map[string][]uint8{},
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; isCreature(c) {
			t.at[c] = len(t.at)
		}
	}
	st.pairs = t
}

// reads reports whether the table answers for st's board as it is.
func (t *pairTable) reads(st *state) bool {
	return t != nil && t.view == st.view && st.noBlock == nil &&
		t.cards == len(st.view.Battlefield.Cards) && t.board == &st.view.Battlefield.Cards[0] &&
		t.protection == st.protectionEvades && t.blockerBars == st.blockerBars &&
		t.attackerBars == st.attackerBars
}

// cell is where the answer for atk and blk at defender is kept, or nil when
// one of them is not a creature of the view's.
func (t *pairTable) cell(defender string, atk, blk *protocol.CardView) *uint8 {
	a, ok := t.at[atk]
	if !ok {
		return nil
	}
	b, ok := t.at[blk]
	if !ok {
		return nil
	}
	ans := t.ans[defender]
	if ans == nil {
		ans = make([]uint8, len(t.at)*len(t.at))
		t.ans[defender] = ans
	}
	return &ans[a*len(t.at)+b]
}
