package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_after_cast.go is Config.UntapWaitsForCast (#7627, bot68's second
// done-when): a planeswalker's plus ability that untaps its targets waits
// for the cast when nothing it picks is tapped yet.
//
// loyalty_before_cast.go makes a free plus ability before an instant or a
// sorcery, since the next window still offers the cast. For a plus that
// untaps (Tezzeret the Seeker's "+1: Untap up to two target artifacts",
// Tyvar, Jubilant Brawler's "+1: Untap up to one target creature") the
// order is the other way round: before the cast its picks are untapped,
// so UntapPicksSkipUntapped prices it as the loyalty alone, and after the
// cast it can untap the rocks the cast tapped. In bot68's seed 6810000,
// turn 8, seat 0, the Seeker's +1 untapped an untapped Thought Vessel and
// Mind Stone "before the cast", and then Assassin's Trophy was cast off
// those rocks. The next window offers the plus again (CR 606.3 limits a
// permanent to one loyalty ability a turn, not a window), so waiting
// loses only the plus a response to the cast might take.
//
// A plus with a tapped pick still goes first: what it untaps may pay for
// the cast. So does one before a cast that spends no mana.

// untapWaitsForCast reports whether the plus ability m, an UntapsTargets
// row, names no tapped pick while the cast of card spends mana.
func (p *Policy) untapWaitsForCast(st *state, m legal.Move, card *protocol.CardView) bool {
	if !p.cfg.UntapWaitsForCast || card == nil || card.ManaCost == "" || card.ManaCost == "{0}" {
		return false
	}
	cp := decode[activateParams](m.Params)
	pv := rowPurpose(st.bf[cp.SourceCardID], cp.AbilityIndex)
	if pv == nil || !pv.UntapsTargets {
		return false
	}
	for _, t := range cp.Targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && c.Tapped {
			return false
		}
	}
	return true
}
