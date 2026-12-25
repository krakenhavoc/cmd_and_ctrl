package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// may_rummage.go is data78's Config.PriceMayRummage (#8026): Thrilling
// Discovery's "you may discard two cards. If you do, draw three cards"
// declared nothing, so its cast was a flat +0.10 and it was cast in 0
// of 45 offers (seed 7878207, rounds 7–16). It now declares Draws 3,
// Discards 2 and Purpose.DrawsIfDiscards. The draws are credited, and
// the discards charged, only when the hand left after the cast holds
// the cards to discard: with fewer, the "if you do" draws nothing. The
// discard prompt itself is #7074's (rummage.go).
//
// Off (BaselineConfig and `heuristic-without:PriceMayRummage`), such a
// purpose is not priced, as before the rummage was declared.

// withRummage folds a declared optional rummage into ps's draws and
// discards when the bot can pay it: the hand, less the card being
// cast, holds at least the cards it would discard.
func (st *state) withRummage(cfg Config, ps purposeSet, self *protocol.CardView) purposeSet {
	if !cfg.PriceMayRummage || (ps.rummageDraws == 0 && ps.rummageDiscards == 0) {
		return ps
	}
	if st.handLeftAfter(self) < ps.rummageDiscards {
		return ps
	}
	ps.draws += ps.rummageDraws
	ps.discards += ps.rummageDiscards
	return ps
}

// handLeftAfter is how many cards the bot holds once `self` leaves its
// hand: the whole hand when self is nil or cast from another zone (a
// flashback from the graveyard).
func (st *state) handLeftAfter(self *protocol.CardView) int {
	if st.seat == nil {
		return 0
	}
	n := st.seat.Hand.Count
	if self == nil {
		return n
	}
	for i := range st.seat.Hand.Cards {
		if st.seat.Hand.Cards[i].InstanceID == self.InstanceID {
			return n - 1
		}
	}
	return n
}
