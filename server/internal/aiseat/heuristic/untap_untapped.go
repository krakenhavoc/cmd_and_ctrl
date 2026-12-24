package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// untap_untapped.go is Config.SelfUntapReadsTapped (#7772): a self-untap
// row (`untap_self`, untap_self.go) read with its source's tapped state.
//
// #2500's rule refuses a self-untap that nets no mana: the source's
// repeatable mana less the row's own cost. It never asked whether the
// source was tapped. In data63's 64 precon games the bot untapped an
// untapped permanent 25 times. Sage of the Maze makes two mana and its
// untap taps a Gate, so it passed the rule and tapped a land to untap a
// Sage that was untapped (4 of 4). Staff of Compleation's "{5}: Untap
// this artifact." declared nothing and was taken as a mana sink at the
// flat activation price: seven times in one main phase at an untapped
// Staff in seed 7950101, 35 mana for nothing (21 of 25).
//
// With the switch on, an untap_self row at an untapped source is
// refused: its whole effect is untapping a permanent that is not
// tapped. At a tapped source #2500's rule decides, as before. A first
// cut also kept the flat price at a tapped source with another non-mana
// {T} row, so the Staff could untap to draw again. In the head to head
// that let a tapped Leyline Dowser tap its own commander, Stella Lee,
// before combat to untap for another mill, and it lost the deal in both
// seatings (seed 7953010), so it was dropped. The Staff now declares
// untap_self, so its untap at a tapped Staff falls under #2500's rule
// too, and the bot no longer pays {5} and 4 life for a second card.

// selfUntapIdle reports whether activating src's row cp is a self-untap
// that gains the bot nothing.
func (p *Policy) selfUntapIdle(st *state, src *protocol.CardView, cp activateParams) bool {
	if p.cfg.SelfUntapReadsTapped && !src.Tapped {
		if row := rowAt(src, cp.AbilityIndex); row != nil && row.UntapSelf {
			return true
		}
	}
	return st.idleSelfUntap(src, cp)
}
